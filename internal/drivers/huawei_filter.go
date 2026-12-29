package drivers

import (
	"fmt"
	"net/url"
	"regexp"
	"time"
)

const (
	lanFilterPage  = "/html/bbsp/macfilter/macfilter.asp"
	lanFilterDel   = "/html/bbsp/macfilter/del.cgi?x=InternetGatewayDevice.X_HW_Security.MacFilter&RequestFile=html/bbsp/macfilter/macfilter.asp"
	wlanFilterPage = "/html/bbsp/wlanmacfilter/wlanmacfilter.asp"
	wlanFilterDel  = "/html/bbsp/wlanmacfilter/del.cgi?x=InternetGatewayDevice.X_HW_Security.WLANMacFilter&RequestFile=html/bbsp/wlanmacfilter/wlanmacfilter.asp"
)

var (
	lanFilterRE  = regexp.MustCompile(`new stMicFilter\("([^"]*)","([^"]*)","([^"]*)"\)|new stMacFilter\("([^"]*)","([^"]*)","([^"]*)"\)`)
	wlanFilterRE = regexp.MustCompile(`new stMacFilter\("([^"]*)","([^"]*)","([^"]*)","([^"]*)"\)`)
)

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

// clearFilterPage deletes every entry, refetching a fresh token before each POST.
// The final read verifies the entries are really gone instead of trusting a 200 response.
func (h *HuaweiDriver) clearFilterPage(label, page, delPath string, re *regexp.Regexp) error {
	html, err := h.fetchHTML(page)
	if err != nil {
		return fmt.Errorf("%s filter page: %w", label, err)
	}
	for _, domain := range filterDomains(html, re) {
		fresh, err := h.fetchHTML(page)
		if err != nil {
			return fmt.Errorf("%s filter refresh: %w", label, err)
		}
		token := getMacToken(fresh)
		if token == "" {
			return fmt.Errorf("%s filter token missing", label)
		}
		data := url.Values{}
		data.Set(domain, "")
		data.Set("x.X_HW_Token", token)
		if _, err := h.postForm(delPath, data); err != nil {
			return fmt.Errorf("delete %s filter %s: %w", label, domain, err)
		}
		time.Sleep(500 * time.Millisecond)
	}
	remaining, err := h.fetchHTML(page)
	if err != nil {
		return fmt.Errorf("%s filter verify: %w", label, err)
	}
	if len(filterDomains(remaining, re)) > 0 {
		return fmt.Errorf("%s filter entries still present after delete", label)
	}
	return nil
}

func (h *HuaweiDriver) UnblockAll() error {
	if err := h.clearFilterPage("LAN", lanFilterPage, lanFilterDel, lanFilterRE); err != nil {
		return err
	}
	if err := h.clearFilterPage("WLAN", wlanFilterPage, wlanFilterDel, wlanFilterRE); err != nil {
		return err
	}
	fmt.Println("OK: All LAN and WLAN blocking entries cleared.")
	return nil
}
