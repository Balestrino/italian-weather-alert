package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func setup(t *testing.T) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(p, []byte("private-fixture-value\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("IWA_POSTGRES_PASSWORD_FILE", p)
	t.Setenv("IWA_CRAWL_TOKEN_FILE", p)
	cursorKey := filepath.Join(t.TempDir(), "cursor-key")
	if err := os.WriteFile(cursorKey, []byte(strings.Repeat("c", 64)), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("IWA_ROLE", "public")
	t.Setenv("IWA_ENVIRONMENT", "")
	t.Setenv("IWA_LISTEN", "")
	t.Setenv("IWA_CONTAINER_ADMIN", "")
	t.Setenv("IWA_ADMIN_PRIVATE_ORIGIN", "")
	t.Setenv("IWA_RUSTFS_URL", "")
	t.Setenv("IWA_CRAWL_URL", "")
	t.Setenv("IWA_PUBLIC_RATE_ALLOWANCE", "")
	t.Setenv("IWA_PUBLIC_RATE_WINDOW_SECONDS", "")
	t.Setenv("IWA_PUBLIC_MAX_PAGE_SIZE", "")
	t.Setenv("IWA_PUBLIC_TRUSTED_PROXIES", "")
	t.Setenv("IWA_PUBLIC_VIEW_TTL_SECONDS", "")
	t.Setenv("IWA_PUBLIC_VIEW_MAX_STORED", "")
	t.Setenv("IWA_PUBLIC_CURSOR_KEY_FILE", cursorKey)
	t.Setenv("IWA_PUBLIC_COPY_ACCESS_ENABLED", "")
	t.Setenv("IWA_PUBLIC_BASE_URL", "")
}

func TestPublicAccessConfiguration(t *testing.T) {
	setup(t)
	c, err := Load()
	if err != nil || c.PublicAllowance != 120 || c.PublicWindow.Seconds() != 60 || c.PublicMaxPageSize != 100 || len(c.PublicTrustedProxies) != 0 || c.PublicViewLifetime != 30*time.Minute || c.PublicViewMaxStored != 2000 || c.PublicCopyAccess {
		t.Fatalf("unexpected defaults: %#v %v", c, err)
	}
	t.Setenv("IWA_PUBLIC_RATE_ALLOWANCE", "17")
	t.Setenv("IWA_PUBLIC_RATE_WINDOW_SECONDS", "31")
	t.Setenv("IWA_PUBLIC_MAX_PAGE_SIZE", "23")
	t.Setenv("IWA_PUBLIC_TRUSTED_PROXIES", "10.0.0.0/8, 2001:db8::1")
	t.Setenv("IWA_PUBLIC_VIEW_TTL_SECONDS", "900")
	t.Setenv("IWA_PUBLIC_VIEW_MAX_STORED", "250")
	c, err = Load()
	if err != nil || c.PublicAllowance != 17 || c.PublicWindow.Seconds() != 31 || c.PublicMaxPageSize != 23 || len(c.PublicTrustedProxies) != 2 || c.PublicViewLifetime != 15*time.Minute || c.PublicViewMaxStored != 250 {
		t.Fatalf("valid public limits rejected: %#v %v", c, err)
	}
	for key, value := range map[string]string{
		"IWA_PUBLIC_RATE_ALLOWANCE":      "0",
		"IWA_PUBLIC_RATE_WINDOW_SECONDS": "bad",
		"IWA_PUBLIC_MAX_PAGE_SIZE":       "1001",
		"IWA_PUBLIC_TRUSTED_PROXIES":     "not-an-address",
		"IWA_PUBLIC_VIEW_TTL_SECONDS":    "59",
		"IWA_PUBLIC_VIEW_MAX_STORED":     "0",
	} {
		setup(t)
		t.Setenv(key, value)
		if _, err := Load(); err == nil {
			t.Errorf("accepted %s=%q", key, value)
		}
	}
	setup(t)
	short := filepath.Join(t.TempDir(), "short-cursor-key")
	if err := os.WriteFile(short, []byte("short"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("IWA_PUBLIC_CURSOR_KEY_FILE", short)
	if _, err := Load(); err == nil {
		t.Fatal("short public cursor key accepted")
	}
	setup(t)
	t.Setenv("IWA_PUBLIC_COPY_ACCESS_ENABLED", "true")
	t.Setenv("IWA_PUBLIC_BASE_URL", "https://alerts.example")
	c, err = Load()
	if err != nil || !c.PublicCopyAccess || c.PublicBaseURL != "https://alerts.example" {
		t.Fatalf("valid copy access config rejected: enabled=%v base=%q err=%v", c.PublicCopyAccess, c.PublicBaseURL, err)
	}
	for _, base := range []string{"", "ftp://alerts.example", "https://user:secret@alerts.example", "https://alerts.example/path"} {
		setup(t)
		t.Setenv("IWA_PUBLIC_COPY_ACCESS_ENABLED", "true")
		t.Setenv("IWA_PUBLIC_BASE_URL", base)
		if _, err := Load(); err == nil {
			t.Errorf("invalid public base URL accepted: %q", base)
		}
	}
	setup(t)
	t.Setenv("IWA_PUBLIC_COPY_ACCESS_ENABLED", "yes")
	if _, err := Load(); err == nil {
		t.Fatal("invalid copy access boolean accepted")
	}
}
func TestPrivateConfiguration(t *testing.T) {
	setup(t)
	c, err := Load()
	if err != nil || c.PostgresPassword != "private-fixture-value" {
		t.Fatal("valid file configuration rejected")
	}
	t.Setenv("IWA_CRAWL_TOKEN_FILE", "/missing/private-fixture-value")
	_, err = Load()
	if err == nil || strings.Contains(err.Error(), "private-fixture-value") {
		t.Fatal("secret path exposed or missing file accepted")
	}
}
func TestAdminBoundary(t *testing.T) {
	setup(t)
	t.Setenv("IWA_ROLE", "admin")
	if _, err := Load(); err != nil {
		t.Fatal(err)
	}
	for _, listen := range []string{"127.0.0.1:8081", "[::1]:8081"} {
		t.Setenv("IWA_LISTEN", listen)
		if _, err := Load(); err != nil {
			t.Fatalf("loopback admin rejected: %s", listen)
		}
	}
	for _, listen := range []string{"0.0.0.0:8081", "[::]:8081", ":8081", "192.0.2.10:8081", "example.test:8081", "localhost:8081", "invalid"} {
		t.Setenv("IWA_LISTEN", listen)
		if _, err := Load(); err == nil {
			t.Fatalf("nonliteral/nonlocal native admin accepted: %s", listen)
		}
	}
	t.Setenv("IWA_LISTEN", "0.0.0.0:8081")
	t.Setenv("IWA_CONTAINER_ADMIN", "true")
	if _, err := Load(); err != nil {
		t.Fatal(err)
	}
}

func TestWorkerRole(t *testing.T) {
	setup(t)
	t.Setenv("IWA_ROLE", "worker")
	if _, err := Load(); err != nil {
		t.Fatal(err)
	}
}
func TestRejectCredentialURLsAndEmptySecrets(t *testing.T) {
	setup(t)
	t.Setenv("IWA_CRAWL_URL", "http://user:private-fixture-value@host")
	_, err := Load()
	if err == nil || strings.Contains(err.Error(), "private-fixture-value") {
		t.Fatal("credential URL accepted or exposed")
	}
	t.Setenv("IWA_CRAWL_URL", "")
	p := filepath.Join(t.TempDir(), "empty")
	_ = os.WriteFile(p, []byte("\n"), 0600)
	t.Setenv("IWA_CRAWL_TOKEN_FILE", p)
	if _, err := Load(); err == nil {
		t.Fatal("empty token accepted")
	}
}

func TestStorageSecretsAreSeparate(t *testing.T) {
	setup(t)
	t.Setenv("IWA_RUSTFS_ACCESS_KEY_FILE", "")
	t.Setenv("IWA_RUSTFS_SECRET_KEY_FILE", "")
	if _, err := Load(); err != nil {
		t.Fatal("public runtime requires storage secrets")
	}
	if _, err := LoadStorage(); err == nil {
		t.Fatal("storage accepted missing credentials")
	}
	path := filepath.Join(t.TempDir(), "key")
	if err := os.WriteFile(path, []byte("private-storage-fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("IWA_RUSTFS_ACCESS_KEY_FILE", path)
	t.Setenv("IWA_RUSTFS_SECRET_KEY_FILE", path)
	t.Setenv("IWA_RUSTFS_BUCKET", "")
	t.Setenv("IWA_COMPRESS_ORIGINALS", "")
	c, err := LoadStorage()
	if err != nil || c.Compress || c.Bucket != "iwa-originals" || c.SecretKey != "private-storage-fixture" {
		t.Fatal("storage configuration rejected")
	}
	t.Setenv("IWA_COMPRESS_ORIGINALS", "true")
	if c, e := LoadStorage(); e != nil || !c.Compress {
		t.Fatal(c.Compress, e)
	}
	t.Setenv("IWA_COMPRESS_ORIGINALS", "invalid")
	if _, e := LoadStorage(); e == nil {
		t.Fatal("invalid setting accepted")
	}
	t.Setenv("IWA_COMPRESS_ORIGINALS", "false")
	t.Setenv("IWA_RUSTFS_SECRET_KEY_FILE", "/private-storage-fixture/missing")
	if _, err = LoadStorage(); err == nil || strings.Contains(err.Error(), "private-storage-fixture") {
		t.Fatal("storage secret path exposed")
	}
}

func TestAdminPrivateOrigin(t *testing.T) {
	setup(t)
	t.Setenv("IWA_ROLE", "admin")
	const key = "IWA_ADMIN_PRIVATE_ORIGIN"
	const base = "https://admin.example.test"
	maxName := strings.Repeat(strings.Repeat("a", 63)+".", 3) + strings.Repeat("b", 61)
	for _, origin := range []string{
		"", base, base + ":1", base + ":8443", base + ":65535",
		"https://ops-2.internal", "https://" + maxName,
	} {
		t.Setenv(key, origin)
		c, err := Load()
		if err != nil || c.AdminPrivateOrigin != origin {
			t.Fatalf("valid origin %q rejected: %v", origin, err)
		}
	}
	for _, origin := range []string{
		"http://admin.example.test", "HTTPS://admin.example.test", "https://*.example.test",
		"https://user:secret@admin.example.test", "https://localhost", "https://127.0.0.1",
		"https://[::1]:8443", "https://127.1", "https://0x7f.0x1", "https://Admin.example.test",
		"https://.test", "https://admin..test", "https://-admin.test", "https://admin-.test",
		"https://a_b.test", "https://à.test", "https://" + strings.Repeat("a", 64) + ".test",
		"https://" + maxName + "b", " " + base, base + "\n", base + ".", base + "/",
		base + "/admin", base + "?", base + "?q=1", base + "#", base + "#fragment",
		base + "," + base, base + " " + base, base + ":", base + ":0", base + ":443",
		base + ":08443", base + ":+1", base + ":65536", base + ":abc", base + ":443:8080",
	} {
		t.Setenv(key, origin)
		if _, err := Load(); err == nil {
			t.Errorf("invalid origin accepted: %q", origin)
		} else if !strings.Contains(err.Error(), key) || strings.Contains(err.Error(), origin) {
			t.Errorf("expected a redacted error naming the setting, got %v", err)
		}
	}
	for _, role := range []string{"public", "worker"} {
		t.Setenv("IWA_ROLE", role)
		t.Setenv(key, "invalid")
		if c, err := Load(); err != nil || c.AdminPrivateOrigin != "" {
			t.Errorf("%s read the admin setting: %v", role, err)
		}
	}
}

func TestEnvironmentDefaultsStrict(t *testing.T) {
	setup(t)
	c, err := Load()
	if err != nil || c.Environment != "production" {
		t.Fatal("strict default", err)
	}
	for _, mode := range []string{"development", "staging", "production"} {
		t.Setenv("IWA_ENVIRONMENT", mode)
		c, err = Load()
		if err != nil || c.Environment != mode {
			t.Fatal(mode, err)
		}
		expected := "127.0.0.1:8080"
		if c.PostgresUser != "iwa_public" {
			t.Fatal("wrong public role")
		}
		if c.Listen != expected {
			t.Fatalf("%s public listener: got %q want %q", mode, c.Listen, expected)
		}
		t.Setenv("IWA_ROLE", "admin")
		c, err = Load()
		if err != nil || c.Listen != "127.0.0.1:8081" {
			t.Fatalf("%s admin listener: %q %v", mode, c.Listen, err)
		}
		t.Setenv("IWA_ROLE", "public")
	}
	t.Setenv("IWA_ENVIRONMENT", "dev")
	if _, err = Load(); err == nil {
		t.Fatal("invalid environment accepted")
	}
}

func TestAdminPasswordFile(t *testing.T) {
	t.Setenv("IWA_ADMIN_PASSWORD_FILE", "")
	if _, err := AdminPassword(); err == nil {
		t.Fatal("missing password accepted")
	}
	file := filepath.Join(t.TempDir(), "password")
	t.Setenv("IWA_ADMIN_PASSWORD_FILE", file)
	for _, value := range []string{"", "short", strings.Repeat("x", 64), strings.Repeat("1", 64) + "\nsecond", strings.Repeat("1", 64)} {
		if err := os.WriteFile(file, []byte(value+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		password, err := AdminPassword()
		if (err == nil) != (value == strings.Repeat("1", 64)) || (err == nil && password != value) {
			t.Fatal("password validation")
		}
	}
}
