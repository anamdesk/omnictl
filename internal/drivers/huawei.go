package drivers

import (
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/anamdesk/omnictl/internal/config"
)

type HuaweiDriver struct {
	cfg config.RouterConfig
	jar *cookiejar.Jar
	cli *http.Client
}

func NewHuaweiDriver(cfg config.RouterConfig) (*HuaweiDriver, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	cli := &http.Client{
		Jar:     jar,
		Timeout: 15 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	return &HuaweiDriver{cfg: cfg, jar: jar, cli: cli}, nil
}

func (h *HuaweiDriver) getRandToken() (string, error) {
	resp, err := h.cli.Get(h.cfg.URL + "/asp/GetRandCount.asp")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %s for /asp/GetRandCount.asp", resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	token := strings.TrimSpace(strings.ReplaceAll(string(body), "\uFEFF", ""))
	if token == "" {
		return "", fmt.Errorf("empty rand token")
	}
	return token, nil
}

func (h *HuaweiDriver) Login() error {
	token, err := h.getRandToken()
	if err != nil {
		return fmt.Errorf("failed to get rand token: %w", err)
	}

	passB64 := base64.StdEncoding.EncodeToString([]byte(h.cfg.Pass))
	data := url.Values{}
	data.Set("UserName", h.cfg.User)
	data.Set("PassWord", passB64)
	data.Set("Language", "english")
	data.Set("x.X_HW_Token", token)

	req, err := http.NewRequest("POST", h.cfg.URL+"/login.cgi", strings.NewReader(data.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")

	resp, err := h.cli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)

	// A successful login leaves at least one session cookie in the jar.
	u, _ := url.Parse(h.cfg.URL)
	if len(h.jar.Cookies(u)) == 0 {
		return fmt.Errorf("login failed: check credentials")
	}
	return nil
}

func (h *HuaweiDriver) fetchHTML(path string) (string, error) {
	resp, err := h.cli.Get(h.cfg.URL + path)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %s for %s", resp.Status, path)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func (h *HuaweiDriver) postForm(path string, data url.Values) (string, error) {
	req, err := http.NewRequest("POST", h.cfg.URL+path, strings.NewReader(data.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	resp, err := h.cli.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %s for %s", resp.Status, path)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func (h *HuaweiDriver) ListDevices(onlineOnly bool) ([]Device, error) {
	html, err := h.postForm("/html/bbsp/common/GetLanUserDevInfo.asp", url.Values{})
	if err != nil {
		return nil, err
	}

	s := html
	s = strings.ReplaceAll(s, "\\x2e", ".")
	s = strings.ReplaceAll(s, "\\x3a", ":")
	s = strings.ReplaceAll(s, "\\x2d", "-")
	s = strings.ReplaceAll(s, "\\x20", " ")

	var devs []Device
	seen := make(map[string]bool)

	re := regexp.MustCompile(`new USERDevice\(([\s\S]*?)\)`)
	matches := re.FindAllStringSubmatch(s, -1)
	for _, m := range matches {
		args := strings.Split(m[1], `","`)
		for i := range args {
			args[i] = strings.Trim(args[i], `"`)
		}
		if len(args) < 10 {
			continue
		}
		d := Device{
			Domain:   args[0],
			IP:       strings.TrimSpace(args[1]),
			MAC:      strings.ToLower(strings.ReplaceAll(args[2], ":", "")),
			Port:     args[3],
			IpType:   args[4],
			DevType:  args[5],
			Status:   args[6],
			PortType: args[7],
			Time:     args[8],
			HostName: args[9],
			Alias:    "--",
		}
		if len(args) > 13 && args[13] != "" {
			d.Alias = args[13]
		}

		key := d.MAC
		if key == "" {
			key = d.IP
		}
		if seen[key] {
			continue
		}
		seen[key] = true

		if onlineOnly && !strings.EqualFold(d.Status, "ONLINE") {
			continue
		}
		devs = append(devs, d)
	}
	return devs, nil
}

func (h *HuaweiDriver) GetStatus() error {
	devs, err := h.ListDevices(false)
	if err != nil {
		return err
	}

	onlineCount := 0
	for _, d := range devs {
		if strings.EqualFold(d.Status, "ONLINE") {
			onlineCount++
		}
	}

	fmt.Printf("Router        : Huawei EG8041V5 (%s)\n", h.cfg.URL)
	fmt.Printf("Admin User    : %s\n", h.cfg.User)
	fmt.Printf("Devices total : %d (online %d)\n\n", len(devs), onlineCount)

	pad := func(s string, n int) string {
		if len(s) > n {
			return s[:n]
		}
		return s + strings.Repeat(" ", n-len(s))
	}

	fmt.Println(pad("HOSTNAME", 24) + pad("IP", 16) + pad("MAC", 20) + pad("PORT", 9) + pad("STATUS", 9) + "ALIAS")
	for _, d := range devs {
		fmt.Println(pad(d.HostName, 24) + pad(d.IP, 16) + pad(d.MAC, 20) + pad(d.Port, 9) + pad(d.Status, 9) + d.Alias)
	}
	return nil
}

func (h *HuaweiDriver) BlockDevice(target string, force bool) error {
	return fmt.Errorf("block command not fully ported in modular driver yet, use unblock-all or status")
}

func (h *HuaweiDriver) UnblockDevice(target string) error {
	return fmt.Errorf("unblock command not fully ported in modular driver yet")
}

func (h *HuaweiDriver) Restart(yes bool) error {
	html, err := h.fetchHTML("/html/ssmp/reset/reset.asp")
	if err != nil {
		return err
	}
	token := getMacToken(html)
	if token == "" {
		return fmt.Errorf("restart token missing")
	}
	if !yes {
		fmt.Print("Restart Huawei router now? Type y to confirm: ")
		var ans string
		fmt.Scanln(&ans)
		if strings.ToLower(strings.TrimSpace(ans)) != "y" {
			fmt.Println("Cancelled.")
			return nil
		}
	}
	data := url.Values{}
	data.Set("x.X_HW_Token", token)
	if _, err := h.postForm("/html/ssmp/reset/set.cgi?x=InternetGatewayDevice.X_HW_DEBUG.SMP.DM.ResetBoard&RequestFile=html/ssmp/reset/reset.asp", data); err != nil {
		return fmt.Errorf("restart command: %w", err)
	}
	fmt.Println("Restart command sent. Router is rebooting...")
	return nil
}
