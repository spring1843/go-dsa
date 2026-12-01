package book

import "testing"

func TestHighlightGo(t *testing.T) {
	tests := []struct {
		src  string
		html string
	}{
		{"", ""},
		{"x := 1", `x := <span class="num">1</span>`},
		{"x @ 'a'", `x @ <span class="str">&#39;a&#39;</span>`},
		{"var f float64 = 1.5", `<span class="kw">var</span> f <span class="typ">float64</span> = <span class="num">1.5</span>`},
		{`func f() string { return "a<b" }`, `<span class="kw">func</span> <span class="fn">f</span>() <span class="typ">string</span> { <span class="kw">return</span> <span class="str">&#34;a&lt;b&#34;</span> }`},
		{"// note\nlen(nil)", "<span class=\"com\">// note</span>\n<span class=\"bi\">len</span>(<span class=\"con\">nil</span>)"},
		{"/*\nA\n*/", "<span class=\"doc\">/*</span>\n<span class=\"doc\">A</span>\n<span class=\"doc\">*/</span>"},
	}

	for i, test := range tests {
		if got := highlightGo(test.src); got != test.html {
			t.Fatalf("Failed test case #%d. Want %q got %q", i, test.html, got)
		}
	}
}
