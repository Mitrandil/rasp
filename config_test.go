package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// withTempConfigDir redirects configPath to a temporary directory for the
// duration of a test.
func withTempConfigDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	old := configDir
	configDir = func() (string, error) { return dir, nil }
	t.Cleanup(func() { configDir = old })
	return dir
}

func TestLoadConfigMissing(t *testing.T) {
	withTempConfigDir(t)

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if cfg != nil {
		t.Fatalf("cfg = %+v, want nil", cfg)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := withTempConfigDir(t)
	want := &Config{Type: "lecturer", ID: 7, Label: "Иванов И.И."}

	if err := SaveConfig(want); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	p := filepath.Join(dir, "rasp", "config.json")
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("config file not written: %v", err)
	}

	got, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if got == nil || *got != *want {
		t.Fatalf("got = %+v, want %+v", got, want)
	}
}

func TestLoadConfigInvalidJSON(t *testing.T) {
	dir := withTempConfigDir(t)
	p := filepath.Join(dir, "rasp", "config.json")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(`{not json`), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadConfig(); err == nil {
		t.Fatal("expected an error for malformed JSON")
	}
}

func TestLoadConfigIncomplete(t *testing.T) {
	cases := map[string]string{
		"zero id":      `{"type":"group","id":0,"label":"X"}`,
		"empty label":  `{"type":"group","id":1,"label":""}`,
		"empty object": `{}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			dir := withTempConfigDir(t)
			p := filepath.Join(dir, "rasp", "config.json")
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}

			cfg, err := LoadConfig()
			if err != nil {
				t.Fatalf("LoadConfig: %v", err)
			}
			if cfg != nil {
				t.Fatalf("cfg = %+v, want nil for incomplete config", cfg)
			}
		})
	}
}

func TestConfigDirError(t *testing.T) {
	old := configDir
	configDir = func() (string, error) { return "", errors.New("no config dir") }
	t.Cleanup(func() { configDir = old })

	if _, err := LoadConfig(); err == nil {
		t.Fatal("LoadConfig: expected error")
	}
	if err := SaveConfig(&Config{Type: "group", ID: 1, Label: "X"}); err == nil {
		t.Fatal("SaveConfig: expected error")
	}
}
