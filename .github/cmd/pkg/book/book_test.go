package book

import (
	"errors"
	"html/template"
	"io/fs"
	"maps"
	"regexp"
	"strings"
	"testing"

	"github.com/spring1843/go-dsa/.github/cmd/pkg/problems"
)

var (
	idRe   = regexp.MustCompile(`id="([^"]+)"`)
	hrefRe = regexp.MustCompile(`href="#([^"]+)"`)
)

func TestBuildHTML(t *testing.T) {
	root := repoRoot(t)
	readmes := map[string]string{}
	for _, section := range problems.OrderedSections {
		readmes[section+"/README.md"] = "# " + section + "\n\n## Rehearsal\n"
	}
	frontMatter := map[string]string{"preface.md": "# Preface\n", "complexity.md": "# Complexity\n"}
	missingProblem := map[string]string{"array/README.md": "# Array\n\n## Rehearsal\n\n- [Missing](./missing_test.go), [Solution](./missing.go)\n"}
	logo := map[string]string{logoPath: "png"}

	tests := []struct {
		conf        *Config
		pages       map[string]int
		contains    []string
		expectedErr error
	}{
		{&Config{Dir: fakeRepo(t), Version: ""}, nil, nil, fs.ErrNotExist},
		{&Config{Dir: fakeRepo(t, readmes), Version: ""}, nil, nil, fs.ErrNotExist},
		{&Config{Dir: fakeRepo(t, readmes, frontMatter, missingProblem), Version: ""}, nil, nil, fs.ErrNotExist},
		{&Config{Dir: fakeRepo(t, readmes, frontMatter), Version: ""}, nil, nil, fs.ErrNotExist},
		{&Config{Dir: fakeRepo(t, readmes, frontMatter, logo), Version: ""}, nil, []string{bookSubtitle, "data:image/png;base64,cG5n"}, nil},
		{&Config{Dir: root, Version: ""}, nil, []string{`class="toc pending"`, "Edition from the main branch", `<span class="toc-page">000</span>`, `<li class="toc-problem"><a href="#array-problem-reverse-array-in-place"><span class="toc-text">Reverse Array In-place</span>`}, nil},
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

func TestBuildHTMLTemplateError(t *testing.T) {
	bookTemplate = template.Must(template.New("broken").Parse("{{.Missing}}"))
	t.Cleanup(func() { bookTemplate = template.Must(template.New("book").Parse(bookHTML)) })

	if _, err := BuildHTML(&Config{Dir: repoRoot(t), Version: ""}, nil); err == nil {
		t.Fatal("Failed test case #0. Want an error from the template got nil")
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

func TestCSSString(t *testing.T) {
	tests := []struct {
		text    string
		escaped string
	}{
		{"", ""},
		{"Stack", "Stack"},
		{`a "b" \c` + "\nd", `a \"b\" \\c d`},
	}

	for i, test := range tests {
		if got := cssString(test.text); got != test.escaped {
			t.Fatalf("Failed test case #%d. Want %q got %q", i, test.escaped, got)
		}
	}
}

// fakeRepo returns a directory with the given files, each a map of path to content.
func fakeRepo(t *testing.T, files ...map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	all := map[string]string{}
	for _, f := range files {
		maps.Copy(all, f)
	}
	for name, content := range all {
		writeFile(t, dir, name, content)
	}
	return dir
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
