package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeEnvFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".env.local")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadEnvPrefixedKeys(t *testing.T) {
	path := writeEnvFile(t, "# comment\n\nHUAWEI_USER:admin\nHUAWEI_PASS:secret\nHUAWEI_URL:http://192.168.18.1/\n")

	cfg, err := LoadEnv("huawei", path)
	if err != nil {
		t.Fatalf("LoadEnv returned error: %v", err)
	}
	if cfg.User != "admin" || cfg.Pass != "secret" || cfg.URL != "http://192.168.18.1" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestLoadEnvLegacyKeysAndDefaultURL(t *testing.T) {
	path := writeEnvFile(t, "user:legacy\npass:legacypass\n")

	cfg, err := LoadEnv("huawei", path)
	if err != nil {
		t.Fatalf("LoadEnv returned error: %v", err)
	}
	if cfg.User != "legacy" || cfg.Pass != "legacypass" {
		t.Fatalf("unexpected credentials: %+v", cfg)
	}
	if cfg.URL != "http://192.168.18.1" {
		t.Fatalf("unexpected default URL: %q", cfg.URL)
	}
}

func TestLoadEnvOtherVendorUsesOwnPrefix(t *testing.T) {
	path := writeEnvFile(t, "TPLINK_USER:tplink\nTPLINK_PASS:secret\nTPLINK_URL:http://192.168.0.1/\n")

	cfg, err := LoadEnv("tplink", path)
	if err != nil {
		t.Fatalf("LoadEnv returned error: %v", err)
	}
	if cfg.User != "tplink" || cfg.Pass != "secret" || cfg.URL != "http://192.168.0.1" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestLoadEnvIgnoresLegacyKeysForOtherVendor(t *testing.T) {
	path := writeEnvFile(t, "TPLINK_USER:tplink\nTPLINK_PASS:secret\nTPLINK_URL:http://192.168.0.1/\nuser:wrong\npass:wrong\nurl:http://wrong\n")

	cfg, err := LoadEnv("tplink", path)
	if err != nil {
		t.Fatalf("LoadEnv returned error: %v", err)
	}
	if cfg.User != "tplink" || cfg.Pass != "secret" || cfg.URL != "http://192.168.0.1" {
		t.Fatalf("legacy keys leaked into non-huawei config: %+v", cfg)
	}
}
