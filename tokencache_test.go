package freeagent

import (
	"os"
	"runtime"
	"testing"
)

func isolateCache(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	for _, key := range []string{"HOME", "XDG_CACHE_HOME", "LocalAppData", "home"} {
		t.Setenv(key, dir)
	}
	old := BaseURL
	t.Cleanup(func() { BaseURL = old })
	BaseURL = "https://api.example.test/v2"
}

func TestTokenCache(t *testing.T) {
	isolateCache(t)
	want := tokenCache{AccessToken: "access", RefreshToken: "refresh"}
	if err := saveTokenCache(want); err != nil {
		t.Fatal(err)
	}
	got, err := loadTokenCache()
	if err != nil || got != want {
		t.Fatalf("cache round trip failed: %v", err)
	}
	path, err := tokenCachePath()
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
		t.Errorf("cache permissions = %o", info.Mode().Perm())
	}
	if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadTokenCache(); err == nil {
		t.Error("accepted malformed cache")
	}
	BaseURL = "https://sandbox.example.test/v2"
	if got, err := loadTokenCache(); err != nil || got != (tokenCache{}) {
		t.Errorf("expected empty cache for another host, got error %v", err)
	}
}
