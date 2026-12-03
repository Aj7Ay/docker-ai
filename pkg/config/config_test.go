package config

import (
	"os"
	"testing"
)

func TestSaveConfigIsPrivate(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	p, _ := GetConfigPath()
	if err := os.WriteFile(p, []byte("{}"), 0o644); err != nil { // file from an older version
		t.Fatal(err)
	}
	if err := SaveConfig(Config{LastContainerName: "web"}); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, want 0600", fi.Mode().Perm())
	}
	c, err := LoadConfig()
	if err != nil || c.LastContainerName != "web" {
		t.Fatalf("round trip: %+v %v", c, err)
	}
}
