package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadExample(t *testing.T) {
	example, err := os.ReadFile("../stan.example.conf")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "stan.conf")
	if err := os.WriteFile(path, example, 0o640); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if c.Publish == nil || c.Publish.URL != "https://report.example.com" {
		t.Errorf("publish = %+v", c.Publish)
	}
}

func TestLoad(t *testing.T) {
	const required = "brief = \"brief.md\"\nreports = \"reports\"\nanthropic_api_key = \"k\"\n"
	cases := []struct {
		name    string
		content string
		wantErr string
	}{
		{"without publish", required, ""},
		{"unknown key", required + "[publish]\nurl = \"https://report.example.com\"\ntoken = \"t\"\nretries = 3\n", "publish.retries"},
		{"plain http to another host", required + "[publish]\nurl = \"http://report.example.com\"\ntoken = \"t\"\n", "https"},
		{"publish without token", required + "[publish]\nurl = \"https://report.example.com\"\n", "publish.token"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "stan.conf")
			if err := os.WriteFile(path, []byte(tc.content), 0o600); err != nil {
				t.Fatal(err)
			}
			c, err := Load(path)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v, want one naming %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if c.Publish != nil {
				t.Errorf("publish = %+v, want nil", c.Publish)
			}
			if c.Model != DefaultModel {
				t.Errorf("model = %q", c.Model)
			}
			if c.Brief != filepath.Join(filepath.Dir(path), "brief.md") {
				t.Errorf("brief = %q, want it next to the configuration", c.Brief)
			}
		})
	}
}

func TestLoadRefusesAConfigurationEveryoneCanRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stan.conf")
	content := "brief = \"brief.md\"\nreports = \"reports\"\nanthropic_api_key = \"k\"\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "leggibile da tutti") {
		t.Fatalf("error = %v, want one about the permissions", err)
	}
}
