package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadGivesUpOnStuckRead(t *testing.T) {
	block := make(chan struct{})
	defer close(block)
	readFile = func(string) ([]byte, error) {
		<-block // like open() on an offloaded iCloud file
		return nil, nil
	}
	loadTimeout = 50 * time.Millisecond
	t.Cleanup(func() { readFile, loadTimeout = os.ReadFile, 10*time.Second })

	start := time.Now()
	_, err := Load("/icloud/portfolio.yaml")
	if err == nil || !strings.Contains(err.Error(), "Download Now") {
		t.Fatalf("expected iCloud hint, got %v", err)
	}
	if os.IsNotExist(err) {
		t.Fatal("timeout must not look like a missing file (main would write a sample config)")
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("Load did not time out")
	}
}

func TestLoadReadsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "portfolio.yaml")
	if err := os.WriteFile(path, []byte("refresh_seconds: 15\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil || c.RefreshSeconds != 15 {
		t.Fatalf("got %+v, %v", c, err)
	}
	if _, err := Load(filepath.Join(t.TempDir(), "missing.yaml")); !os.IsNotExist(err) {
		t.Fatalf("missing file should stay IsNotExist, got %v", err)
	}
}
