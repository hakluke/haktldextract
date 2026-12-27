package main

import (
	"testing"

	"github.com/hakluke/tldextract"
)

func TestFormatDomainSkipsInvalid(t *testing.T) {
	cases := []struct {
		name   string
		result *tldextract.Result
	}{
		{name: "nil", result: nil},
		{name: "malformed", result: &tldextract.Result{Flag: tldextract.Malformed}},
		{name: "ipv4", result: &tldextract.Result{Flag: tldextract.Ip4, Root: "192.168.0.1"}},
		{name: "empty root", result: &tldextract.Result{Flag: tldextract.Domain, Tld: "com"}},
		{name: "empty tld", result: &tldextract.Result{Flag: tldextract.Domain, Root: "example"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := formatDomain(tc.result, false)
			if ok || got != "" {
				t.Fatalf("expected invalid input to be skipped, got %q ok=%v", got, ok)
			}
		})
	}
}

func TestFormatDomainValid(t *testing.T) {
	result := &tldextract.Result{Flag: tldextract.Domain, Sub: "www", Root: "google", Tld: "com"}

	got, ok := formatDomain(result, false)
	if !ok || got != "google.com" {
		t.Fatalf("base domain: got %q ok=%v", got, ok)
	}

	got, ok = formatDomain(result, true)
	if !ok || got != "www.google.com" {
		t.Fatalf("subdomain: got %q ok=%v", got, ok)
	}

	noSub := &tldextract.Result{Flag: tldextract.Domain, Root: "google", Tld: "com"}
	got, ok = formatDomain(noSub, true)
	if !ok || got != "google.com" {
		t.Fatalf("subdomain flag without sub: got %q ok=%v", got, ok)
	}
}
