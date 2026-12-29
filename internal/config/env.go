package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type RouterConfig struct {
	User string
	Pass string
	URL  string
}

// LoadEnv reads .env.local for a specific vendor profile (e.g. HUAWEI_ or TPLINK_).
// Falls back to interactive prompt if credentials are missing.
func LoadEnv(vendor string, envPath string) (RouterConfig, error) {
	if envPath == "" {
		envPath = ".env.local"
	}

	cfg := RouterConfig{}
	prefix := strings.ToUpper(vendor) + "_"

	file, err := os.Open(envPath)
	if err == nil {
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				key := strings.TrimSpace(parts[0])
				val := strings.TrimSpace(parts[1])
				if key == prefix+"USER" || key == "user" && vendor == "huawei" {
					cfg.User = val
				} else if key == prefix+"PASS" || key == "pass" && vendor == "huawei" {
					cfg.Pass = val
				} else if key == prefix+"URL" || key == "url" && vendor == "huawei" {
					cfg.URL = val
				}
			}
		}
	}

	// Fallback defaults for huawei if not set
	if cfg.URL == "" && strings.ToLower(vendor) == "huawei" {
		cfg.URL = "http://192.168.18.1"
	}
	cfg.URL = strings.TrimRight(cfg.URL, "/")

	reader := bufio.NewReader(os.Stdin)
	if cfg.User == "" {
		fmt.Printf("Enter username for %s: ", vendor)
		text, _ := reader.ReadString('\n')
		cfg.User = strings.TrimSpace(text)
	}
	if cfg.Pass == "" {
		fmt.Printf("Enter password for %s: ", vendor)
		text, _ := reader.ReadString('\n')
		cfg.Pass = strings.TrimSpace(text)
	}

	if cfg.User == "" || cfg.Pass == "" {
		return cfg, fmt.Errorf("credentials cannot be empty")
	}

	return cfg, nil
}
