package domain

import (
	"errors"
	"testing"
)

func TestWhoisHeld(t *testing.T) {
	cases := []struct {
		name  string
		whois func(string, ...string) (string, error)
		held  bool
		err   error
	}{
		{"pir reserved", answer("This name is reserved by the Registry in accordance with ICANN Policy."), true, nil},
		{"tv reserved", answer("Reserved Domain Name\nURL of the ICANN Whois Inaccuracy Complaint Form"), true, nil},
		{"ky not available", answer(">>> This name is not available for registration:\nreserved"), true, nil},
		{"radix free", answer(">>> Domain a0.tech is available for registration"), false, nil},
		{"verisign no match", answer(`No match for "AF.CC".`), false, nil},
		{"on record", answer("Domain Name: X\nRegistrar: Example\nCreation Date: 2020-01-01"), true, nil},
		{"unclear", answer("% nothing useful here"), false, nil},
		{"refused", answer("Service unavailable, please try again later"), false, ErrRegistryRefused},
		{"no answer", nil, false, ErrNoAnswer},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fakeNet{whois: c.whois}.install(t)
			held, err := WhoisHeld("x.test")
			if held != c.held || !errors.Is(err, c.err) {
				t.Fatalf("WhoisHeld = %v, %v; want %v, %v", held, err, c.held, c.err)
			}
		})
	}
}

func TestAvailableIgnoresNegation(t *testing.T) {
	if isAvailableFromWHOIS("this name is not available for registration") {
		t.Fatal("negated availability read as available")
	}
	if !isAvailableFromWHOIS("domain a0.tech is available for registration") {
		t.Fatal("availability not recognised")
	}
}

func answer(s string) func(string, ...string) (string, error) {
	return func(string, ...string) (string, error) { return s, nil }
}
