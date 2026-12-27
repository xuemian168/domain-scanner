package generator

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func collect(t *testing.T, opts Options) []string {
	t.Helper()
	gen, err := Generate(context.Background(), opts)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	var out []string
	for d := range gen.Domains {
		out = append(out, d)
	}
	<-gen.Done
	if got := *gen.Generated; got != int64(len(out)) {
		t.Fatalf("Generated = %d, want %d", got, len(out))
	}
	return out
}

func TestGenerate(t *testing.T) {
	tests := []struct {
		name  string
		opts  Options
		count int
		first string
		last  string
	}{
		{"digits len2", Options{Length: 2, Suffix: ".li", Pattern: "d"}, 100, "00.li", "99.li"},
		{"letters len1", Options{Length: 1, Suffix: ".cx", Pattern: "D"}, 26, "a.cx", "z.cx"},
		{"alnum len1", Options{Length: 1, Suffix: ".io", Pattern: "a"}, 36, "a.io", "9.io"},
		{"regex prefix", Options{Length: 3, Suffix: ".li", Pattern: "D", Regex: "^ab"}, 26, "aba.li", "abz.li"},
		{"backreference", Options{Length: 3, Suffix: ".li", Pattern: "D", Regex: `^(.)\1{2}$`}, 26, "aaa.li", "zzz.li"},
		{"dictionary", Options{Suffix: ".com", Words: []string{"foo", "bar"}, Length: 9, Pattern: "x"}, 2, "foo.com", "bar.com"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := collect(t, tt.opts)
			if len(got) != tt.count {
				t.Fatalf("count = %d, want %d", len(got), tt.count)
			}
			if got[0] != tt.first || got[len(got)-1] != tt.last {
				t.Fatalf("first/last = %s/%s, want %s/%s", got[0], got[len(got)-1], tt.first, tt.last)
			}
		})
	}
}

func TestGenerateErrors(t *testing.T) {
	tests := []struct {
		name string
		opts Options
		want string
	}{
		{"bad pattern", Options{Length: 3, Pattern: "x"}, "invalid pattern"},
		{"zero length", Options{Length: 0, Pattern: "D"}, "length"},
		{"bad regex", Options{Length: 3, Pattern: "D", Regex: "("}, "invalid regex"},
		{"dangerous regex", Options{Length: 3, Pattern: "D", Regex: "(.*)*"}, "dangerous"},
		{"too large", Options{Length: 40, Pattern: "a"}, "too large"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Generate(context.Background(), tt.opts)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want containing %q", err, tt.want)
			}
		})
	}
}

func TestGenerateCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	gen, err := Generate(ctx, Options{Length: 6, Suffix: ".li", Pattern: "a"})
	if err != nil {
		t.Fatal(err)
	}
	<-gen.Domains
	cancel()
	select {
	case <-gen.Done:
	case <-time.After(2 * time.Second):
		t.Fatal("generator did not stop after cancel")
	}
}

func TestSample(t *testing.T) {
	res, err := Sample(Options{Length: 3, Suffix: ".li", Pattern: "D", Regex: "^ab"}, 3, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Exhausted || res.Matched != 26 || res.Scanned != 26*26*26 {
		t.Fatalf("unexpected result: %+v", res)
	}
	if strings.Join(res.Samples, ",") != "aba.li,abb.li,abc.li" {
		t.Fatalf("samples = %v", res.Samples)
	}

	res, err = Sample(Options{Length: 8, Suffix: ".li", Pattern: "a"}, 2, 20*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if res.Exhausted || len(res.Samples) != 2 {
		t.Fatalf("budget not respected: %+v", res)
	}
}

func TestParseDictionary(t *testing.T) {
	words, err := ParseDictionary(strings.NewReader("Foo\n\nbar\nfoo\nhello world\n  baz  \n"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(words, ",") != "foo,bar,baz" {
		t.Fatalf("words = %v", words)
	}
	if _, err := ParseDictionary(strings.NewReader("\n \n")); !errors.Is(err, ErrEmptyDictionary) {
		t.Fatalf("err = %v, want ErrEmptyDictionary", err)
	}
}

func TestParseDictionaryStripsBOM(t *testing.T) {
	// Files saved by Windows editors (e.g. Notepad) start with a UTF-8 BOM.
	words, err := ParseDictionary(strings.NewReader("\ufeffFoo\r\nbar\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(words, ",") != "foo,bar" {
		t.Fatalf("words = %q, want [foo bar]", words)
	}
	// A BOM-only first line must not produce a bogus word.
	words, err = ParseDictionary(strings.NewReader("\ufeff\nbaz\n"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(words, ",") != "baz" {
		t.Fatalf("words = %q, want [baz]", words)
	}
}
