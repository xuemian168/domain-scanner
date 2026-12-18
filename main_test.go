package main

import (
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
)

func silence(t *testing.T) {
	t.Helper()
	devnull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	oldOut, oldErr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = devnull, devnull
	t.Cleanup(func() { os.Stdout, os.Stderr = oldOut, oldErr; devnull.Close() })
}

func TestRunFlags(t *testing.T) {
	silence(t)
	empty := filepath.Join(t.TempDir(), "empty.txt")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"help", []string{"-h"}, ""},
		{"help flag", []string{"-help"}, ""},
		{"version", []string{"-version"}, ""},
		{"unknown flag", []string{"-nope"}, "not defined"},
		{"bad regex", []string{"-r", "("}, "regex"},
		{"bad pattern", []string{"-p", "x"}, "pattern"},
		{"missing dict", []string{"-dict", "/does/not/exist.txt"}, "dictionary"},
		{"empty dict", []string{"-dict", empty, "-l", "5"}, "dictionary"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := runFlags(tt.args)
			if tt.wantErr == "" && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Fatalf("err = %v, want %q", err, tt.wantErr)
			}
		})
	}
}

func TestRunUIFlags(t *testing.T) {
	silence(t)
	if err := runUI([]string{"-h"}); err != nil {
		t.Fatalf("help: %v", err)
	}
	if err := runUI([]string{"-nope"}); err == nil {
		t.Fatal("expected flag error")
	}
	if err := runUI([]string{"-port", "-5", "-no-browser"}); err == nil {
		t.Fatal("expected listen error for invalid port")
	}
}

func TestRunDispatch(t *testing.T) {
	silence(t)
	old := os.Args
	defer func() { os.Args = old }()
	os.Args = []string{"domain-scanner", "-version"}
	if err := run(); err != nil {
		t.Fatal(err)
	}
	os.Args = []string{"domain-scanner", "ui", "-nope"}
	if err := run(); err == nil {
		t.Fatal("expected ui flag error")
	}
}

func TestResolveVersion(t *testing.T) {
	build := func(v string, ok bool) func() (*debug.BuildInfo, bool) {
		return func() (*debug.BuildInfo, bool) {
			return &debug.BuildInfo{Main: debug.Module{Version: v}}, ok
		}
	}
	tests := []struct {
		name, in string
		read     func() (*debug.BuildInfo, bool)
		want     string
	}{
		{"ldflags wins", "v1.6.0", build("v9.9.9", true), "v1.6.0"},
		{"go install", "dev", build("v1.6.0", true), "v1.6.0"},
		{"local build", "dev", build("(devel)", true), "dev"},
		{"no build info", "dev", build("", false), "dev"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveVersion(tt.in, tt.read); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
