package reserved

import "testing"

func TestIsReservedDomain(t *testing.T) {
	tests := []struct {
		domain string
		want   bool
	}{
		{"a.com", true},          // single letter
		{"ab.li", true},          // two letters
		{"12.de", true},          // two digits
		{"123.de", true},         // three digits
		{"x1.io", true},          // very short
		{"google.com", true},     // brand
		{"LOGIN.net", true},      // generic term, case-insensitive
		{"db2.org", true},        // technical prefix + digits
		{"server.cx", true},      // technical prefix
		{"127.li", true},         // IP-like
		{"network.net", true},    // TLD-specific rule
		{"deutschland.de", true}, // TLD-specific rule
		{"abc.li", false},
		{"1234.de", false},
		{"qzxv.com", false},
		{"serverless.io", false}, // prefix + letters is not a technical pattern
		{"network.com", false},   // only reserved under .net
		{"nodot", false},
	}
	for _, tt := range tests {
		if got := IsReservedDomain(tt.domain); got != tt.want {
			t.Errorf("IsReservedDomain(%q) = %v, want %v", tt.domain, got, tt.want)
		}
	}
}

func TestIsReservedByTLD(t *testing.T) {
	if !IsReservedByTLD("liechtenstein.li") || IsReservedByTLD("liechtenstein.com") {
		t.Error("TLD rules not applied per TLD")
	}
	if IsReservedByTLD("www.xyz") {
		t.Error("TLD without rules should not be reserved")
	}
	if IsReservedByTLD("nodot") {
		t.Error("input without a dot")
	}
}

func TestCheckTechnicalPattern(t *testing.T) {
	tests := map[string]bool{
		"api":   true,
		"api42": true,
		"42":    false,
		"apix":  false,
		"":      false,
	}
	initReservedPatterns()
	for name, want := range tests {
		if got := checkTechnicalPattern(name); got != want {
			t.Errorf("checkTechnicalPattern(%q) = %v, want %v", name, got, want)
		}
	}
}
