package drivers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestGetMacToken(t *testing.T) {
	html := `<input type="hidden" id="hwonttoken" value="abc123">`
	if got := getMacToken(html); got != "abc123" {
		t.Fatalf("getMacToken = %q, want abc123", got)
	}
	if got := getMacToken("<html></html>"); got != "" {
		t.Fatalf("getMacToken missing = %q, want empty", got)
	}
}

func TestFilterDomainsLAN(t *testing.T) {
	html := `new stMicFilter("Domain1","aa:bb","x");new stMacFilter("Domain2","cc:dd","y");new stMacFilter("", "", "")`
	got := filterDomains(html, lanFilterRE)
	want := []string{"Domain1", "Domain2"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("filterDomains = %v, want %v", got, want)
	}
}

func TestFilterDomainsWLAN(t *testing.T) {
	html := `new stMacFilter("WlanDomain1","aa:bb","cc:dd","other")`
	got := filterDomains(html, wlanFilterRE)
	want := []string{"WlanDomain1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("filterDomains = %v, want %v", got, want)
	}
}

func renderFilterPage(entries map[string]string, wlan bool) string {
	html := `<input id="hwonttoken" value="tok">`
	if wlan {
		html += `<script>var SSIDBandList = new Array(new stSsidBandInfo("InternetGatewayDevice.LANDevice.1.WLANConfiguration.1","x","y"),new stSsidBandInfo("InternetGatewayDevice.LANDevice.1.WLANConfiguration.5","x","y"),null);</script>`
		for key, mac := range entries {
			parts := strings.SplitN(key, "|", 2)
			escSSID := strings.ReplaceAll(parts[1], "-", `\x2d`)
			escMAC := strings.ReplaceAll(mac, ":", `\x3a`)
			html += fmt.Sprintf(`new stMacFilter("%s","%s","dev","%s");`, parts[0], escSSID, escMAC)
		}
		return html
	}
	for domain, mac := range entries {
		escMAC := strings.ReplaceAll(mac, ":", `\x3a`)
		html += fmt.Sprintf(`new stMacFilter("%s","%s","--");`, domain, escMAC)
	}
	return html
}

func TestUnblockAllHandlesDomainRenumbering(t *testing.T) {
	lanEntries := map[string]string{"Lan1": "aa:bb:cc:dd:ee:ff", "Lan2": "11:22:33:44:55:66"}
	deletes := 0

	mux := http.NewServeMux()
	mux.HandleFunc("/html/bbsp/macfilter/macfilter.asp", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, renderFilterPage(lanEntries, false))
	})
	mux.HandleFunc("/html/bbsp/macfilter/del.cgi", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		for k := range r.Form {
			if _, ok := lanEntries[k]; ok {
				delete(lanEntries, k)
				deletes++
			}
		}
		if len(lanEntries) == 1 {
			for k, v := range lanEntries {
				delete(lanEntries, k)
				lanEntries["Lan1"] = v
			}
		}
	})
	mux.HandleFunc("/html/bbsp/wlanmacfilter/wlanmacfilter.asp", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, renderFilterPage(nil, true))
	})

	d := newTestDriver(t, mux.ServeHTTP)
	if err := d.UnblockAll(); err != nil {
		t.Fatalf("UnblockAll returned error: %v", err)
	}
	if deletes != 2 || len(lanEntries) != 0 {
		t.Fatalf("deletes = %d, remaining = %v", deletes, lanEntries)
	}
}

func TestListBlockedParsesLANAndWLANEntries(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/html/bbsp/macfilter/macfilter.asp", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `new stMacFilter("Lan1","62\x3a65\x3a6f\x3a5b\x3afd\x3a8a","\x2d\x2d");`)
	})
	mux.HandleFunc("/html/bbsp/wlanmacfilter/wlanmacfilter.asp", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `new stMacFilter("Wlan1","SSID\x2d5","netctl","62\x3a65\x3a6f\x3a5b\x3afd\x3a8a");`)
	})

	d := newTestDriver(t, mux.ServeHTTP)
	entries, err := d.ListBlocked()
	if err != nil {
		t.Fatalf("ListBlocked returned error: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("got %d entries, want 2: %+v", len(entries), entries)
	}
	lan, wlan := entries[0], entries[1]
	if lan.Network != "LAN" || lan.MAC != "62:65:6f:5b:fd:8a" || lan.Name != "--" {
		t.Fatalf("unexpected LAN entry: %+v", lan)
	}
	if wlan.Network != "WLAN" || wlan.SSID != "SSID-5" || wlan.MAC != "62:65:6f:5b:fd:8a" || wlan.Name != "netctl" {
		t.Fatalf("unexpected WLAN entry: %+v", wlan)
	}
}

func TestBlockDeviceAddsLANAndAllWLANSSIDs(t *testing.T) {
	lanEntries := map[string]string{}
	wlanEntries := map[string]string{}
	lanAdds, wlanAdds := 0, 0

	mux := http.NewServeMux()
	mux.HandleFunc("/html/bbsp/macfilter/macfilter.asp", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, renderFilterPage(lanEntries, false))
	})
	mux.HandleFunc("/html/bbsp/macfilter/add.cgi", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.Form.Get("x.X_HW_Token") != "tok" {
			t.Errorf("unexpected token: %q", r.Form.Get("x.X_HW_Token"))
		}
		mac := r.Form.Get("x.SourceMACAddress")
		if mac != "aa:bb:cc:dd:ee:ff" {
			t.Errorf("unexpected MAC: %q", mac)
		}
		lanEntries["Lan-"+mac] = mac
		lanAdds++
	})
	mux.HandleFunc("/html/bbsp/wlanmacfilter/wlanmacfilter.asp", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, renderFilterPage(wlanEntries, true))
	})
	mux.HandleFunc("/html/bbsp/wlanmacfilter/add.cgi", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.Form.Get("x.X_HW_Token") != "tok" {
			t.Errorf("unexpected token: %q", r.Form.Get("x.X_HW_Token"))
		}
		if r.Form.Get("x.Enable") != "1" {
			t.Errorf("Enable = %q, want 1", r.Form.Get("x.Enable"))
		}
		mac := r.Form.Get("x.SourceMACAddress")
		ssid := r.Form.Get("x.SSIDName")
		wlanEntries["Wlan-"+ssid+"|"+ssid] = mac
		wlanAdds++
	})

	d := newTestDriver(t, mux.ServeHTTP)
	if err := d.BlockDevice("aa:bb:cc:dd:ee:ff", true); err != nil {
		t.Fatalf("BlockDevice returned error: %v", err)
	}
	if lanAdds != 1 || wlanAdds != 2 {
		t.Fatalf("adds = lan %d wlan %d, want 1 and 2", lanAdds, wlanAdds)
	}
	if err := d.BlockDevice("aa:bb:cc:dd:ee:ff", true); err != nil {
		t.Fatalf("second BlockDevice returned error: %v", err)
	}
	if lanAdds != 1 || wlanAdds != 2 {
		t.Fatalf("duplicate block changed adds: lan %d wlan %d", lanAdds, wlanAdds)
	}
}

func TestBlockDeviceUnknownTarget(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/html/bbsp/common/GetLanUserDevInfo.asp", func(w http.ResponseWriter, r *http.Request) {})
	d := newTestDriver(t, mux.ServeHTTP)
	if err := d.BlockDevice("unknown-host", true); err == nil {
		t.Fatal("BlockDevice succeeded for unknown target")
	}
}

func setStdin(t *testing.T, input string) {
	t.Helper()
	old := os.Stdin
	f, err := os.CreateTemp(t.TempDir(), "stdin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(input); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	os.Stdin = f
	t.Cleanup(func() {
		os.Stdin = old
		f.Close()
	})
}

func TestUnblockDeviceDeletesOnlyTargetMAC(t *testing.T) {
	target := "aa:bb:cc:dd:ee:ff"
	other := "11:22:33:44:55:66"
	lanEntries := map[string]string{"LanTarget": target, "LanOther": other}
	wlanEntries := map[string]string{
		"WlanTarget|SSID-1": target,
		"WlanOther|SSID-5":  other,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/html/bbsp/macfilter/macfilter.asp", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, renderFilterPage(lanEntries, false))
	})
	mux.HandleFunc("/html/bbsp/macfilter/del.cgi", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		for k := range r.Form {
			if k != "x.X_HW_Token" {
				delete(lanEntries, k)
			}
		}
	})
	mux.HandleFunc("/html/bbsp/wlanmacfilter/wlanmacfilter.asp", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, renderFilterPage(wlanEntries, true))
	})
	mux.HandleFunc("/html/bbsp/wlanmacfilter/del.cgi", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		for k := range r.Form {
			if k == "x.X_HW_Token" || k == "x" || k == "RequestFile" {
				continue
			}
			for key := range wlanEntries {
				if key == k || strings.HasPrefix(key, k+"|") {
					delete(wlanEntries, key)
				}
			}
		}
	})

	setStdin(t, "y\n")
	d := newTestDriver(t, mux.ServeHTTP)
	if err := d.UnblockDevice(target); err != nil {
		t.Fatalf("UnblockDevice returned error: %v", err)
	}
	if _, ok := lanEntries["LanTarget"]; ok || len(lanEntries) != 1 {
		t.Fatalf("LAN entries after unblock = %v", lanEntries)
	}
	if _, ok := wlanEntries["WlanTarget|SSID-1"]; ok || len(wlanEntries) != 1 {
		t.Fatalf("WLAN entries after unblock = %v", wlanEntries)
	}
}
