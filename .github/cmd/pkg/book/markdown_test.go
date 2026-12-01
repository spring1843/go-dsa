package book

import (
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	tests := []struct {
		markdown string
		html     string
	}{
		{"", ""},
		{"# Title\n\nSome text.", "<p>Some text.</p>\n"},
		{"## Big O\n", "<h2 id=\"x-big-o\">Big O</h2>\n"},
		{"## A\n## A", "<h2 id=\"x-a\">A</h2>\n<h2 id=\"x-a-1\">A</h2>\n"},
		{"## Rehearsal\n### P\n## Rehearsal Solutions\n### P", "<h2 id=\"x-rehearsal\">Rehearsal</h2>\n<h3 id=\"x-problem-p\" class=\"problem\">P</h3>\n<h2 id=\"x-rehearsal-solutions\">Rehearsal Solutions</h2>\n<h3 id=\"x-solution-p\" class=\"solution\">P</h3>\n"},
		{"Line one\nline two", "<p>Line one line two</p>\n"},
		{"- a\n- b", "<ul>\n<li>a</li>\n<li>b</li>\n</ul>\n"},
		{"3. a\n4. b", "<ol start=\"3\">\n<li>a</li>\n<li>b</li>\n</ol>\n"},
		{"- a\n  more\n- b", "<ul>\n<li>a more</li>\n<li>b</li>\n</ul>\n"},
		{"- a\n# B", "<ul>\n<li>a</li>\n</ul>\n"},
		{"- a\n\nText", "<ul>\n<li>a</li>\n</ul>\n<p>Text</p>\n"},
		{"1. a\n   - b\n2. c", "<ol>\n<li>a\n<ul>\n<li>b</li>\n</ul>\n</li>\n<li>c</li>\n</ol>\n"},
		{"- a\n\n  - b\n- c", "<ul>\n<li>a\n<ul>\n<li>b</li>\n</ul>\n</li>\n<li>c</li>\n</ul>\n"},
		{"> quote", "<blockquote>\n<p>quote</p>\n</blockquote>\n"},
		{"---", "<hr>\n"},
		{"```\na < b\n```", "<pre class=\"code\" style=\"font-size:8.50pt\"><code><span class=\"line\">a &lt; b</span></code></pre>\n"},
		{"```Go\nx := 1\n\ny\n```", "<pre class=\"code go\" style=\"font-size:8.50pt\"><code><span class=\"line\">x := <span class=\"num\">1</span></span><span class=\"line\"> </span><span class=\"line\">y</span></code></pre>\n"},
		{"```ASCII\n[]\n```", "<figure><pre class=\"ascii\" style=\"font-size:8.50pt\">[]</pre></figure>\n"},
		{"```ASCII\n[Figure 2] A box.\n\n[]\n```", "<figure><pre class=\"ascii\" style=\"font-size:8.50pt\">[]</pre><figcaption><span class=\"figure-label\">Figure 2</span> A box.</figcaption></figure>\n"},
	}

	for i, test := range tests {
		r := newRenderer("", "x-", map[string]int{}, func(_, dest string) string { return dest })
		r.render(test.markdown)
		if got := r.out.String(); got != test.html {
			t.Fatalf("Failed test case #%d. Want %q got %q", i, test.html, got)
		}
	}
}

func TestInline(t *testing.T) {
	tests := []struct {
		markdown string
		html     string
	}{
		{"", ""},
		{"a < b", "a &lt; b"},
		{"`x*y`", "<code>x*y</code>"},
		{"**bold** and *em* and _em_", "<strong>bold</strong> and <em>em</em> and <em>em</em>"},
		{"O(n*Log n) and O(n*Log n)", "O(n*Log n) and O(n*Log n)"},
		{"snake_case_name", "snake_case_name"},
		{`\*not em\*`, "*not em*"},
		{`"quoted" and it's`, "“quoted” and it’s"},
		{"[the `list`](../linkedlist/)", `<a class="internal" href="#ch-linkedlist">the <code>list</code></a>`},
		{"[Go](https://go.dev)", `<a class="external" href="https://go.dev">Go</a>`},
		{"[Big O](#big-o)", `<a class="internal" href="#x-big-o">Big O</a>`},
		{"![logo](https://x/y.png)", `<img src="https://x/y.png" alt="logo">`},
		{"[not a link] here", "[not a link] here"},
		{`\a`, `\a`},
		{`\`, `\`},
		{"`open", "`open"},
		{"`` a`b ``", "<code>a`b</code>"},
		{"[a](b", "[a](b"},
		{"[a", "[a"},
		{`[a\]b](c)`, `<a class="external" href="https://github.com/spring1843/go-dsa/tree/main/stack/c">a]b</a>`},
		{"*open", "*open"},
		{"* not em*", "* not em*"},
		{"*a `*` b*", "<em>a <code>*</code> b</em>"},
		{"*a* b*", "<em>a</em> b*"},
		{"**a*", "*<em>a</em>"},
		{"'single' (\"x\")", "‘single’ (“x”)"},
		{"![logo", "![logo"},
	}

	resolve := linkResolver("", map[string]string{})
	for i, test := range tests {
		r := newRenderer("stack", "x-", map[string]int{}, resolve)
		if got := r.inline(test.markdown); got != test.html {
			t.Fatalf("Failed test case #%d. Want %q got %q", i, test.html, got)
		}
	}
}

func TestLinkResolver(t *testing.T) {
	tests := []struct {
		version string
		dir     string
		dest    string
		link    string
	}{
		{"", "", "https://go.dev", "https://go.dev"},
		{"", "", "#top", "#top"},
		{"", "", "./array/README.md", "#ch-array"},
		{"", "stack", "../queue", "#ch-queue"},
		{"", "", "./complexity.md", "#ch-complexity"},
		{"", "heap", "./heap_sort_test.go", "#heap-problem-heap-sort"},
		{"", "heap", "./other.go#L1", "https://github.com/spring1843/go-dsa/tree/main/heap/other.go#L1"},
		{"refs/tags/v1.0.0", "", "./LICENSE", "https://github.com/spring1843/go-dsa/tree/refs/tags/v1.0.0/LICENSE"},
		{"", "", "../outside", "../outside"},
	}

	for i, test := range tests {
		resolve := linkResolver(test.version, map[string]string{"heap/heap_sort_test.go": "#heap-problem-heap-sort"})
		if got := resolve(test.dir, test.dest); got != test.link {
			t.Fatalf("Failed test case #%d. Want %q got %q", i, test.link, got)
		}
	}
}

func TestSlugify(t *testing.T) {
	tests := []struct {
		title string
		slug  string
	}{
		{"", ""},
		{"Big O", "big-o"},
		{"Depth First Search - DFS", "depth-first-search-dfs"},
		{"O(n*Log n)", "o-n-log-n"},
	}

	for i, test := range tests {
		if got := slugify(test.title); got != test.slug {
			t.Fatalf("Failed test case #%d. Want %q got %q", i, test.slug, got)
		}
	}
}

func TestFontSize(t *testing.T) {
	tests := []struct {
		lines   []string
		minSize float64
		size    float64
	}{
		{nil, minCodeSizePt, maxCodeSizePt},
		{[]string{strings.Repeat("x", 200)}, minASCIISizePt, minASCIISizePt},
		{[]string{strings.Repeat("x", 500)}, minCodeSizePt, minCodeSizePt},
		{[]string{"\t\tx"}, minCodeSizePt, maxCodeSizePt},
	}

	for i, test := range tests {
		if got := fontSize(test.lines, test.minSize); got != test.size {
			t.Fatalf("Failed test case #%d. Want %v got %v", i, test.size, got)
		}
	}
}
