package drivers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/anamdesk/omnictl/internal/config"
)

func newTestDriver(t *testing.T, handler http.HandlerFunc) *HuaweiDriver {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	d, err := NewHuaweiDriver(config.RouterConfig{URL: srv.URL, User: "admin", Pass: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestLoginGetsTokenAndCookie(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/asp/GetRandCount.asp", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "\uFEFFtok-123")
	})
	mux.HandleFunc("/login.cgi", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		if r.Form.Get("UserName") != "admin" || r.Form.Get("PassWord") != "c2VjcmV0" || r.Form.Get("x.X_HW_Token") != "tok-123" {
			t.Errorf("unexpected login form: %v", r.Form)
		}
		http.SetCookie(w, &http.Cookie{Name: "SessionID", Value: "abc", Path: "/"})
	})
	d := newTestDriver(t, mux.ServeHTTP)
	if err := d.Login(); err != nil {
		t.Fatalf("Login returned error: %v", err)
	}
}

func TestLoginFailsWithoutCookie(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/asp/GetRandCount.asp", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "tok") })
	mux.HandleFunc("/login.cgi", func(w http.ResponseWriter, r *http.Request) {})
	d := newTestDriver(t, mux.ServeHTTP)
	if err := d.Login(); err == nil {
		t.Fatal("Login succeeded without session cookie")
	}
}

func TestListDevicesUnescapesAndDedupes(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/html/bbsp/common/GetLanUserDevInfo.asp", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `new USERDevice("InternetGatewayDevice.DeviceInfo.X","192\x2e168\x2e18\x2e5","AA\x3aBB\x3aCC\x3aDD\x3aEE\x3aFF","LAN1","0","PC","Online","LAN","0","laptop","","","","My Laptop")`)
	})
	d := newTestDriver(t, mux.ServeHTTP)
	devs, err := d.ListDevices(false)
	if err != nil {
		t.Fatalf("ListDevices returned error: %v", err)
	}
	if len(devs) != 1 {
		t.Fatalf("got %d devices, want 1: %+v", len(devs), devs)
	}
	got := devs[0]
	if got.IP != "192.168.18.5" || got.MAC != "aabbccddeeff" || got.HostName != "laptop" || got.Alias != "My Laptop" {
		t.Fatalf("unexpected device: %+v", got)
	}
}

func TestUnblockAllDeletesEntriesAndVerifies(t *testing.T) {
	var mu sync.Mutex
	lanEntries := []string{"Domain1"}
	lanDeletes := 0

	mux := http.NewServeMux()
	mux.HandleFunc("/html/bbsp/macfilter/macfilter.asp", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		fmt.Fprint(w, `<input id="hwonttoken" value="fresh-token">`)
		for _, entry := range lanEntries {
			fmt.Fprintf(w, `new stMacFilter("%s","aa:bb","x");`, entry)
		}
	})
	mux.HandleFunc("/html/bbsp/macfilter/del.cgi", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		if r.Form.Get("x.X_HW_Token") != "fresh-token" {
			t.Errorf("unexpected token: %q", r.Form.Get("x.X_HW_Token"))
		}
		if _, ok := r.Form["Domain1"]; !ok {
			t.Errorf("missing Domain1 field: %v", r.Form)
		}
		lanEntries = nil
		lanDeletes++
	})
	mux.HandleFunc("/html/bbsp/wlanmacfilter/wlanmacfilter.asp", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<input id="hwonttoken" value="fresh-token">`)
	})

	d := newTestDriver(t, mux.ServeHTTP)
	if err := d.UnblockAll(); err != nil {
		t.Fatalf("UnblockAll returned error: %v", err)
	}
	if lanDeletes != 1 {
		t.Fatalf("lan deletes = %d, want 1", lanDeletes)
	}
}

func TestRestartReportsPostFailure(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/html/ssmp/reset/reset.asp", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<input id="hwonttoken" value="tok">`)
	})
	mux.HandleFunc("/html/ssmp/reset/set.cgi", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})

	d := newTestDriver(t, mux.ServeHTTP)
	if err := d.Restart(true); err == nil {
		t.Fatal("Restart returned nil when POST failed")
	}
}

func TestRestartMissingToken(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/html/ssmp/reset/reset.asp", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "<html></html>")
	})
	d := newTestDriver(t, mux.ServeHTTP)
	if err := d.Restart(true); err == nil {
		t.Fatal("Restart returned nil without token")
	}
}
