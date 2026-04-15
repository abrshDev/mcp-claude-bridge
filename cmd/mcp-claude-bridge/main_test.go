package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestRedactURL(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"https://host:5183/mcp", "https://host:5183/mcp"},
		{"https://user:s3cret@host:5183/mcp", "https://REDACTED@host:5183/mcp"},
		{"https://user@host/mcp", "https://REDACTED@host/mcp"},
		{"not a url", "not a url"},
		{"", ""},
		{"https://host/mcp?token=abc", "https://host/mcp?token=abc"},
		{"https://u:p@host/mcp?token=abc", "https://REDACTED@host/mcp?token=abc"},
	}
	for _, tc := range cases {
		if got := redactURL(tc.in); got != tc.want {
			t.Errorf("redactURL(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
func TestVersionFlag(t *testing.T) {
	var out bytes.Buffer

	exit := run(
		[]string{"--version"},
		os.Stdin,
		&out,
		os.Stderr,
	)

	if exit != 0 {
		t.Fatalf("expected exit 0, got %d", exit)
	}

	got := strings.TrimSpace(out.String())
	if got != "dev" {
		t.Fatalf("expected dev, got %q", got)
	}
}
