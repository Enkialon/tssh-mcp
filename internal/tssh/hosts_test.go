package tssh

import (
	"os"
	"path/filepath"
	"testing"

	"tssh-mcp/internal/config"
)

func TestParseSSHConfig(t *testing.T) {
	dir := t.TempDir()
	extra := filepath.Join(dir, "extra.conf")
	if err := os.WriteFile(extra, []byte(
		"Host extra\n  HostName 10.0.0.9\n  User bob\n  Port 2222\n",
	), 0o600); err != nil {
		t.Fatal(err)
	}

	cfgPath := filepath.Join(dir, "config")
	content := "Host a b\n  HostName example.com\n  User alice\n\n" +
		"Host *.wild !negated\n  User nobody\n\n" +
		"Host=c\n  Port=2200\n\n" +
		"Include extra.conf\n"
	if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	hosts, warnings, err := parseSSHConfig(cfgPath)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}

	got := map[string]Host{}
	for _, h := range hosts {
		got[h.Name] = h
	}
	if len(got) != 4 {
		t.Fatalf("got %d hosts (%v), want 4", len(got), hosts)
	}
	if _, ok := got["*.wild"]; ok {
		t.Error("wildcard host should be skipped")
	}
	if h := got["a"]; h.HostName != "example.com" || h.User != "alice" {
		t.Errorf("host a = %+v", h)
	}
	if h := got["b"]; h.HostName != "example.com" || h.User != "alice" {
		t.Errorf("host b = %+v", h)
	}
	if h := got["c"]; h.Port != 2200 {
		t.Errorf("host c port = %d, want 2200", h.Port)
	}
	if h := got["extra"]; h.HostName != "10.0.0.9" || h.User != "bob" || h.Port != 2222 {
		t.Errorf("included host = %+v", h)
	}
}

func TestHostAllowed(t *testing.T) {
	c := &Client{cfg: &config.Config{AllowedHosts: []string{"prod-*", "10.0.0.5"}}}
	tests := []struct {
		host Host
		want bool
	}{
		{Host{Name: "prod-db"}, true},
		{Host{Name: "staging-db"}, false},
		{Host{Name: "jump", HostName: "10.0.0.5"}, true},
		{Host{Name: "jump", HostName: "10.0.0.6"}, false},
	}
	for _, tt := range tests {
		if got := c.hostAllowed(tt.host); got != tt.want {
			t.Errorf("hostAllowed(%+v) = %v, want %v", tt.host, got, tt.want)
		}
	}
}

func TestShellQuote(t *testing.T) {
	got := shellQuote("/tmp/it's here")
	want := `'/tmp/it'\''s here'`
	if got != want {
		t.Errorf("shellQuote = %q, want %q", got, want)
	}
}

func TestLimitedBuffer(t *testing.T) {
	b := newLimitedBuffer(5)
	n, err := b.Write([]byte("abcdefgh"))
	if err != nil || n != 8 {
		t.Fatalf("Write = %d, %v", n, err)
	}
	if b.String() != "abcde" {
		t.Errorf("content = %q", b.String())
	}
	if !b.Truncated() {
		t.Error("Truncated() = false")
	}
}
