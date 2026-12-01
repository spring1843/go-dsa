package book

import (
	"errors"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	idRe   = regexp.MustCompile(`id="([^"]+)"`)
	hrefRe = regexp.MustCompile(`href="#([^"]+)"`)
)

func TestBuildHTML(t *testing.T) {
	root, err := filepath.Abs("../../../..")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		conf        *Config
		pages       map[string]int
		contains    []string
		expectedErr error
	}{
		{&Config{Dir: t.TempDir(), Version: ""}, nil, nil, fs.ErrNotExist},
		{&Config{Dir: root, Version: ""}, nil, []string{`class="toc pending"`, "Edition from the main branch", `<span class="toc-page">000</span>`}, nil},
		{&Config{Dir: root, Version: "refs/tags/v1.2.0"}, map[string]int{"ch-preface": 7}, []string{"Version 1.2.0", `<span class="toc-page">7</span>`, "Chapter 1 · Complexity Analysis"}, nil},
	}

	for i, test := range tests {
		got, err := BuildHTML(test.conf, test.pages)
		if !errors.Is(err, test.expectedErr) {
			t.Fatalf("Failed test case #%d. Want error %v got %v", i, test.expectedErr, err)
		}
		for _, want := range test.contains {
			if !strings.Contains(got, want) {
				t.Fatalf("Failed test case #%d. Want the book to contain %q", i, want)
			}
		}
		if err == nil {
			assertInternalLinks(t, i, got)
		}
	}
}

func TestEdition(t *testing.T) {
	tests := []struct {
		version string
		edition string
	}{
		{"", "Edition from the main branch"},
		{"v1.0.0", "Version 1.0.0"},
		{"refs/tags/v2.1.0-rc1", "Version 2.1.0-rc1"},
	}

	for i, test := range tests {
		if got := edition(test.version); got != test.edition {
			t.Fatalf("Failed test case #%d. Want %q got %q", i, test.edition, got)
		}
	}
}

// assertInternalLinks fails the test when a link in the book points to an element that does not exist.
func assertInternalLinks(t *testing.T, i int, document string) {
	t.Helper()
	ids := map[string]bool{}
	for _, m := range idRe.FindAllStringSubmatch(document, -1) {
		ids[m[1]] = true
	}
	for _, m := range hrefRe.FindAllStringSubmatch(document, -1) {
		if !ids[m[1]] {
			t.Fatalf("Failed test case #%d. Link to #%s has no target", i, m[1])
		}
	}
}
