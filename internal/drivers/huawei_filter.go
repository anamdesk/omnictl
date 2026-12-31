package drivers

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	lanFilterPage  = "/html/bbsp/macfilter/macfilter.asp"
	lanFilterDel   = "/html/bbsp/macfilter/del.cgi?x=InternetGatewayDevice.X_HW_Security.MacFilter&RequestFile=html/bbsp/macfilter/macfilter.asp"
	lanFilterAdd   = "/html/bbsp/macfilter/add.cgi?x=InternetGatewayDevice.X_HW_Security.MacFilter&RequestFile=html/bbsp/macfilter/macfilter.asp"
	wlanFilterPage = "/html/bbsp/wlanmacfilter/wlanmacfilter.asp"
	wlanFilterDel  = "/html/bbsp/wlanmacfilter/del.cgi?x=InternetGatewayDevice.X_HW_Security.WLANMacFilter&RequestFile=html/bbsp/wlanmacfilter/wlanmacfilter.asp"
	wlanFilterAdd  = "/html/bbsp/wlanmacfilter/add.cgi?x=InternetGatewayDevice.X_HW_Security.WLANMacFilter&RequestFile=html/bbsp/wlanmacfilter/wlanmacfilter.asp"
)

var (
	lanFilterRE  = regexp.MustCompile(`new stMicFilter\("([^"]*)","([^"]*)","([^"]*)"\)|new stMacFilter\("([^"]*)","([^"]*)","([^"]*)"\)`)
	wlanFilterRE = regexp.MustCompile(`new stMacFilter\("([^"]*)","([^"]*)","([^"]*)","([^"]*)"\)`)
	ssidBandRE   = regexp.MustCompile(`stSsidBandInfo\("[^"]*WLANConfiguration\.(\d+)"`)
)

type filterEntry struct {
	domain string
	mac    string
	ssid   string
	name   string
}

func getMacToken(html string) string {
	re := regexp.MustCompile(`id="hwonttoken"\s+value="([^"]+)"`)
	m := re.FindStringSubmatch(html)
	if len(m) > 1 {
		return m[1]
	}
	return ""
}

func filterDomains(html string, re *regexp.Regexp) []string {
	var domains []string
	for _, m := range re.FindAllStringSubmatch(html, -1) {
		domain := m[1]
		if domain == "" && len(m) > 4 {
			domain = m[4]
		}
		if domain != "" {
			domains = append(domains, domain)
		}
	}
	return domains
}

func decodeEscapes(s string) string {
	return strings.NewReplacer(
		`\x2e`, ".", `\x3a`, ":", `\x2d`, "-", `\x20`, " ",
	).Replace(s)
}

func normalizeMAC(s string) string {
	s = strings.ToLower(strings.TrimSpace(decodeEscapes(s)))
	return strings.NewReplacer(":", "", "-", "").Replace(s)
}

func validMAC(mac string) bool {
	if len(mac) != 12 {
		return false
	}
	for _, r := range mac {
		if !strings.ContainsRune("0123456789abcdef", r) {
			return false
		}
	}
	return true
}

func formatMAC(mac string) string {
	if len(mac) != 12 {
		return mac
	}
	parts := make([]string, 0, 6)
	for i := 0; i < 12; i += 2 {
		parts = append(parts, mac[i:i+2])
	}
	return strings.Join(parts, ":")
}

func parseFilterEntries(html string, re *regexp.Regexp, wlan bool) []filterEntry {
	var entries []filterEntry
	for _, m := range re.FindAllStringSubmatch(html, -1) {
		var e filterEntry
		if wlan {
			if len(m) < 5 {
				continue
			}
			e.domain = m[1]
			e.ssid = decodeEscapes(m[2])
			e.name = decodeEscapes(m[3])
			e.mac = normalizeMAC(m[4])
		} else if m[1] != "" && len(m) > 2 {
			e.domain = m[1]
			e.mac = normalizeMAC(m[2])
			if len(m) > 3 {
				e.name = decodeEscapes(m[3])
			}
		} else if len(m) > 5 {
			e.domain = m[4]
			e.mac = normalizeMAC(m[5])
			if len(m) > 6 {
				e.name = decodeEscapes(m[6])
			}
		}
		if e.domain != "" {
			entries = append(entries, e)
		}
	}
	return entries
}

func hasMAC(entries []filterEntry, mac string) bool {
	for _, e := range entries {
		if e.mac == mac {
			return true
		}
	}
	return false
}

func hasMACForSSID(entries []filterEntry, mac, ssid string) bool {
	for _, e := range entries {
		if e.mac == mac && e.ssid == ssid {
			return true
		}
	}
	return false
}

func wlanSSIDs(html string) []string {
	seen := map[string]bool{}
	var ssids []string
	for _, m := range ssidBandRE.FindAllStringSubmatch(html, -1) {
		ssid := "SSID-" + m[1]
		if !seen[ssid] {
			seen[ssid] = true
			ssids = append(ssids, ssid)
		}
	}
	return ssids
}

func confirmAction(prompt string) bool {
	fmt.Print(prompt)
	var ans string
	fmt.Scanln(&ans)
	if strings.ToLower(strings.TrimSpace(ans)) != "y" {
		fmt.Println("Cancelled.")
		return false
	}
	return true
}

// deleteFilterPage deletes matching entries one at a time, refetching the page
// (and token) before each POST so renumbered domains stay valid.
func (h *HuaweiDriver) deleteFilterPage(label, page, delPath string, re *regexp.Regexp, wlan bool, onlyMAC string) error {
	html, err := h.fetchHTML(page)
	if err != nil {
		return fmt.Errorf("%s filter page: %w", label, err)
	}
	initial := 0
	for _, e := range parseFilterEntries(html, re, wlan) {
		if onlyMAC == "" || e.mac == onlyMAC {
			initial++
		}
	}

	for attempt := 0; attempt <= initial; attempt++ {
		html, err = h.fetchHTML(page)
		if err != nil {
			return fmt.Errorf("%s filter refresh: %w", label, err)
		}
		entries := parseFilterEntries(html, re, wlan)
		var target *filterEntry
		for i := range entries {
			if onlyMAC == "" || entries[i].mac == onlyMAC {
				target = &entries[i]
				break
			}
		}
		if target == nil {
			return nil
		}
		token := getMacToken(html)
		if token == "" {
			return fmt.Errorf("%s filter token missing", label)
		}
		data := url.Values{}
		data.Set(target.domain, "")
		data.Set("x.X_HW_Token", token)
		if _, err := h.postForm(delPath, data); err != nil {
			return fmt.Errorf("delete %s filter %s: %w", label, target.domain, err)
		}
		time.Sleep(500 * time.Millisecond)
	}

	remaining, err := h.fetchHTML(page)
	if err != nil {
		return fmt.Errorf("%s filter verify: %w", label, err)
	}
	entries := parseFilterEntries(remaining, re, wlan)
	if onlyMAC == "" {
		if len(entries) > 0 {
			return fmt.Errorf("%s filter entries still present after delete", label)
		}
		return nil
	}
	if hasMAC(entries, onlyMAC) {
		return fmt.Errorf("%s filter entry for %s still present after delete", label, onlyMAC)
	}
	return nil
}

func (h *HuaweiDriver) addFilterEntry(page, addPath, mac, label, name string, wlan bool, ssid string) error {
	html, err := h.fetchHTML(page)
	if err != nil {
		return fmt.Errorf("%s filter page: %w", label, err)
	}
	token := getMacToken(html)
	if token == "" {
		return fmt.Errorf("%s filter token missing", label)
	}
	data := url.Values{}
	data.Set("x.SourceMACAddress", formatMAC(mac))
	data.Set("x.X_HW_Token", token)
	if wlan {
		data.Set("x.SSIDName", ssid)
		data.Set("x.DeviceName", name)
		data.Set("x.Enable", "1")
	} else {
		data.Set("x.DeviceAlias", name)
	}
	if _, err := h.postForm(addPath, data); err != nil {
		return fmt.Errorf("add %s filter %s: %w", label, mac, err)
	}
	time.Sleep(500 * time.Millisecond)
	return nil
}

func (h *HuaweiDriver) resolveTargetMAC(target string) (string, Device, error) {
	t := strings.TrimSpace(target)
	if t == "" {
		return "", Device{}, fmt.Errorf("device target is empty")
	}
	if mac := normalizeMAC(t); validMAC(mac) {
		return mac, Device{}, nil
	}
	devs, err := h.ListDevices(false)
	if err != nil {
		return "", Device{}, err
	}
	var matches []Device
	for _, d := range devs {
		if strings.EqualFold(d.IP, t) || strings.EqualFold(d.HostName, t) || strings.EqualFold(d.Alias, t) {
			matches = append(matches, d)
		}
	}
	if len(matches) == 0 {
		return "", Device{}, fmt.Errorf("device not found: %s", target)
	}
	if len(matches) > 1 {
		return "", Device{}, fmt.Errorf("ambiguous device target %q; use its IP or MAC", target)
	}
	mac := normalizeMAC(matches[0].MAC)
	if !validMAC(mac) {
		return "", Device{}, fmt.Errorf("device %s has invalid MAC %q", target, matches[0].MAC)
	}
	return mac, matches[0], nil
}

func deviceLabel(d Device) string {
	if d.Alias != "" && d.Alias != "--" {
		return d.Alias
	}
	if d.HostName != "" {
		return d.HostName
	}
	return "--"
}

func (h *HuaweiDriver) BlockDevice(target string, force bool) error {
	mac, dev, err := h.resolveTargetMAC(target)
	if err != nil {
		return err
	}
	name := deviceLabel(dev)
	if !force && !confirmAction(fmt.Sprintf("Block %s (%s) on Huawei router? Type y to confirm: ", mac, name)) {
		return nil
	}

	lanHTML, err := h.fetchHTML(lanFilterPage)
	if err != nil {
		return fmt.Errorf("LAN filter page: %w", err)
	}
	wlanHTML, err := h.fetchHTML(wlanFilterPage)
	if err != nil {
		return fmt.Errorf("WLAN filter page: %w", err)
	}
	ssids := wlanSSIDs(wlanHTML)
	if len(ssids) == 0 {
		return fmt.Errorf("no WLAN SSIDs found on router")
	}

	if !hasMAC(parseFilterEntries(lanHTML, lanFilterRE, false), mac) {
		if err := h.addFilterEntry(lanFilterPage, lanFilterAdd, mac, "LAN", name, false, ""); err != nil {
			return err
		}
	}
	wlanEntries := parseFilterEntries(wlanHTML, wlanFilterRE, true)
	for _, ssid := range ssids {
		if hasMACForSSID(wlanEntries, mac, ssid) {
			continue
		}
		if err := h.addFilterEntry(wlanFilterPage, wlanFilterAdd, mac, "WLAN "+ssid, name, true, ssid); err != nil {
			return err
		}
	}

	lanAfter, err := h.fetchHTML(lanFilterPage)
	if err != nil {
		return fmt.Errorf("LAN filter verify: %w", err)
	}
	if !hasMAC(parseFilterEntries(lanAfter, lanFilterRE, false), mac) {
		return fmt.Errorf("LAN filter entry for %s missing after add", mac)
	}
	wlanAfterHTML, err := h.fetchHTML(wlanFilterPage)
	if err != nil {
		return fmt.Errorf("WLAN filter verify: %w", err)
	}
	wlanAfter := parseFilterEntries(wlanAfterHTML, wlanFilterRE, true)
	for _, ssid := range ssids {
		if !hasMACForSSID(wlanAfter, mac, ssid) {
			return fmt.Errorf("WLAN filter entry for %s on %s missing after add", mac, ssid)
		}
	}
	fmt.Printf("OK: Blocked %s.\n", mac)
	return nil
}

func (h *HuaweiDriver) UnblockDevice(target string) error {
	mac, _, err := h.resolveTargetMAC(target)
	if err != nil {
		return err
	}
	if !confirmAction(fmt.Sprintf("Unblock %s on Huawei router? Type y to confirm: ", mac)) {
		return nil
	}
	if err := h.deleteFilterPage("LAN", lanFilterPage, lanFilterDel, lanFilterRE, false, mac); err != nil {
		return err
	}
	if err := h.deleteFilterPage("WLAN", wlanFilterPage, wlanFilterDel, wlanFilterRE, true, mac); err != nil {
		return err
	}
	fmt.Printf("OK: Unblocked %s.\n", mac)
	return nil
}

func (h *HuaweiDriver) ListBlocked() ([]BlockedEntry, error) {
	lanHTML, err := h.fetchHTML(lanFilterPage)
	if err != nil {
		return nil, fmt.Errorf("LAN filter page: %w", err)
	}
	wlanHTML, err := h.fetchHTML(wlanFilterPage)
	if err != nil {
		return nil, fmt.Errorf("WLAN filter page: %w", err)
	}
	var out []BlockedEntry
	for _, e := range parseFilterEntries(lanHTML, lanFilterRE, false) {
		name := e.name
		if name == "" {
			name = "--"
		}
		out = append(out, BlockedEntry{Network: "LAN", MAC: formatMAC(e.mac), Name: name})
	}
	for _, e := range parseFilterEntries(wlanHTML, wlanFilterRE, true) {
		name := e.name
		if name == "" {
			name = "--"
		}
		out = append(out, BlockedEntry{Network: "WLAN", SSID: e.ssid, MAC: formatMAC(e.mac), Name: name})
	}
	return out, nil
}

func (h *HuaweiDriver) UnblockAll() error {
	if err := h.deleteFilterPage("LAN", lanFilterPage, lanFilterDel, lanFilterRE, false, ""); err != nil {
		return err
	}
	if err := h.deleteFilterPage("WLAN", wlanFilterPage, wlanFilterDel, wlanFilterRE, true, ""); err != nil {
		return err
	}
	fmt.Println("OK: All LAN and WLAN blocking entries cleared.")
	return nil
}
