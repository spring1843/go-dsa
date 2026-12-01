package book

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// problemClass is the class attribute of the heading of a rehearsal problem.
const problemClass = ` class="problem"`

// heading is a heading found while rendering a Markdown document.
type heading struct {
	Level   int
	Title   string
	ID      string
	Problem bool
}

type (
	blockKind int

	listNode struct {
		ordered bool
		start   int
		indent  int
		items   []*listItem
	}
	listItem struct {
		text []string
		sub  []*listNode
	}
	listBuilder struct {
		root  *listNode
		stack []*listNode
	}
)

const (
	blockText blockKind = iota
	blockBlank
	blockFence
	blockHeading
	blockList
	blockQuote
	blockRule
)

const (
	contentWidthPt = 360.0
	monoCharWidth  = 0.61
	maxCodeSizePt  = 8.5
	minCodeSizePt  = 7.0
	minASCIISizePt = 4.5
	tabWidth       = 4
	fence          = "```"
)

var (
	headingRe    = regexp.MustCompile(`^(#{1,6})\s+(.*?)\s*#*\s*$`)
	listMarkerRe = regexp.MustCompile(`^(\s*)([-*+]|\d+[.)])\s+(.*)$`)
	figureRe     = regexp.MustCompile(`^\[Figure (\d+)\]\s*(.*)$`)
	tagRe        = regexp.MustCompile(`<[^>]*>`)
)

// renderer turns the Markdown subset used in this repository into HTML.
type renderer struct {
	dir        string
	idPrefix   string
	ids        map[string]int
	resolve    func(dir, dest string) string
	title      string
	headings   []heading
	inProblems bool
	inAnswers  bool
	out        strings.Builder
}

func newRenderer(dir, idPrefix string, ids map[string]int, resolve func(dir, dest string) string) *renderer {
	return &renderer{
		dir:        dir,
		idPrefix:   idPrefix,
		ids:        ids,
		resolve:    resolve,
		title:      "",
		headings:   nil,
		inProblems: false,
		inAnswers:  false,
		out:        strings.Builder{},
	}
}

func (r *renderer) render(src string) {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")

	var paragraph []string
	for i := 0; i < len(lines); {
		kind := kindOf(lines[i])
		if kind == blockText {
			paragraph = append(paragraph, strings.TrimSpace(lines[i]))
			i++
			continue
		}

		r.paragraph(paragraph)
		paragraph = nil
		i = r.block(kind, lines, i)
	}
	r.paragraph(paragraph)
}

func (r *renderer) paragraph(lines []string) {
	if len(lines) > 0 {
		r.out.WriteString("<p>" + r.inline(strings.Join(lines, " ")) + "</p>\n")
	}
}

func kindOf(line string) blockKind {
	trimmed := strings.TrimSpace(line)
	switch {
	case strings.HasPrefix(trimmed, fence):
		return blockFence
	case trimmed == "":
		return blockBlank
	case headingRe.MatchString(line):
		return blockHeading
	case listMarkerRe.MatchString(line):
		return blockList
	case strings.HasPrefix(trimmed, ">"):
		return blockQuote
	case trimmed == "---" || trimmed == "***":
		return blockRule
	}
	return blockText
}

// block writes the block of the given kind that starts at lines[i] and returns the index of the line after it.
func (r *renderer) block(kind blockKind, lines []string, i int) int {
	switch kind {
	case blockFence:
		return r.fenced(lines, i)
	case blockHeading:
		m := headingRe.FindStringSubmatch(lines[i])
		r.heading(len(m[1]), m[2])
	case blockList:
		return r.list(lines, i)
	case blockQuote:
		return r.quote(lines, i)
	case blockRule:
		r.out.WriteString("<hr>\n")
	case blockText, blockBlank:
	}
	return i + 1
}

func (r *renderer) fenced(lines []string, i int) int {
	lang := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[i]), fence))
	var code []string
	for i++; i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), fence); i++ {
		code = append(code, lines[i])
	}
	r.codeBlock(lang, code)
	return i + 1
}

func (r *renderer) quote(lines []string, i int) int {
	var quote []string
	for ; i < len(lines) && kindOf(lines[i]) == blockQuote; i++ {
		quote = append(quote, strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(lines[i]), ">"), " "))
	}
	r.out.WriteString("<blockquote>\n")
	r.render(strings.Join(quote, "\n"))
	r.out.WriteString("</blockquote>\n")
	return i
}

func (r *renderer) heading(level int, text string) {
	title := plainText(r.inline(text))
	if level == 1 && r.title == "" {
		r.title = title
		return
	}

	slug, class := r.classify(level, title)
	id := r.uniqueID(r.idPrefix + slug)
	r.headings = append(r.headings, heading{Level: level, Title: title, ID: id, Problem: class == problemClass})
	fmt.Fprintf(&r.out, "<h%d id=\"%s\"%s>%s</h%d>\n", level, id, class, r.inline(text), level)
}

// classify returns the slug and class attribute of a heading, which depend on whether it is a problem or a solution.
func (r *renderer) classify(level int, title string) (string, string) {
	slug := slugify(title)
	if level == 2 {
		r.inProblems, r.inAnswers = title == "Rehearsal", title == "Rehearsal Solutions"
		return slug, ""
	}

	switch {
	case level == 3 && r.inProblems:
		return "problem-" + slug, problemClass
	case level == 3 && r.inAnswers:
		return "solution-" + slug, ` class="solution"`
	}
	return slug, ""
}

func (r *renderer) uniqueID(id string) string {
	n := r.ids[id]
	r.ids[id] = n + 1
	if n == 0 {
		return id
	}
	return id + "-" + strconv.Itoa(n)
}

func (r *renderer) list(lines []string, i int) int {
	builder := &listBuilder{root: nil, stack: nil}
	for ; i < len(lines) && listContinues(lines, i); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" {
			continue
		}
		if m := listMarkerRe.FindStringSubmatch(lines[i]); m != nil {
			builder.add(indentOf(lines[i]), m[2], m[3])
			continue
		}
		top := builder.stack[len(builder.stack)-1]
		item := top.items[len(top.items)-1]
		item.text = append(item.text, trimmed)
	}

	r.writeList(builder.root)
	return i
}

func listContinues(lines []string, i int) bool {
	switch kindOf(lines[i]) {
	case blockBlank:
		next := nextNonBlank(lines, i)
		return next >= 0 && (kindOf(lines[next]) == blockList || indentOf(lines[next]) >= 2)
	case blockFence, blockHeading:
		return false
	case blockText, blockList, blockQuote, blockRule:
	}
	return true
}

func (b *listBuilder) add(indent int, marker, text string) {
	for len(b.stack) > 1 && b.stack[len(b.stack)-1].indent > indent {
		b.stack = b.stack[:len(b.stack)-1]
	}

	if len(b.stack) == 0 || b.stack[len(b.stack)-1].indent < indent {
		start, err := strconv.Atoi(strings.TrimRight(marker, ".)"))
		node := &listNode{ordered: err == nil, start: start, indent: indent, items: nil}
		if len(b.stack) == 0 {
			b.root = node
		} else {
			top := b.stack[len(b.stack)-1]
			parent := top.items[len(top.items)-1]
			parent.sub = append(parent.sub, node)
		}
		b.stack = append(b.stack, node)
	}

	top := b.stack[len(b.stack)-1]
	top.items = append(top.items, &listItem{text: []string{text}, sub: nil})
}

func (r *renderer) writeList(node *listNode) {
	tag := "ul"
	switch {
	case !node.ordered:
		r.out.WriteString("<ul>\n")
	case node.start != 1:
		tag = "ol"
		fmt.Fprintf(&r.out, "<ol start=\"%d\">\n", node.start)
	default:
		tag = "ol"
		r.out.WriteString("<ol>\n")
	}

	for _, item := range node.items {
		r.out.WriteString("<li>" + r.inline(strings.Join(item.text, " ")))
		for _, sub := range item.sub {
			r.out.WriteString("\n")
			r.writeList(sub)
		}
		r.out.WriteString("</li>\n")
	}
	r.out.WriteString("</" + tag + ">\n")
}

func (r *renderer) codeBlock(lang string, code []string) {
	for len(code) > 0 && strings.TrimSpace(code[len(code)-1]) == "" {
		code = code[:len(code)-1]
	}

	switch strings.ToLower(lang) {
	case "ascii":
		r.figure(code)
	case "go":
		fmt.Fprintf(&r.out, "<pre class=\"code go\" style=\"font-size:%.2fpt\"><code>%s</code></pre>\n",
			fontSize(code, minCodeSizePt), codeLines(highlightGo(strings.Join(code, "\n"))))
	default:
		fmt.Fprintf(&r.out, "<pre class=\"code\" style=\"font-size:%.2fpt\"><code>%s</code></pre>\n",
			fontSize(code, minCodeSizePt), codeLines(html.EscapeString(strings.Join(code, "\n"))))
	}
}

func (r *renderer) figure(code []string) {
	caption := ""
	if len(code) > 0 {
		if m := figureRe.FindStringSubmatch(strings.TrimSpace(code[0])); m != nil {
			caption = fmt.Sprintf(`<figcaption><span class="figure-label">Figure %s</span> %s</figcaption>`, m[1], r.inline(m[2]))
			code = code[1:]
		}
	}
	for len(code) > 0 && strings.TrimSpace(code[0]) == "" {
		code = code[1:]
	}

	fmt.Fprintf(&r.out, "<figure><pre class=\"ascii\" style=\"font-size:%.2fpt\">%s</pre>%s</figure>\n",
		fontSize(code, minASCIISizePt), html.EscapeString(strings.Join(code, "\n")), caption)
}

// codeLines wraps each line of highlighted code in a block, so a long line that wraps keeps a hanging indent.
func codeLines(highlighted string) string {
	var b strings.Builder
	for line := range strings.SplitSeq(highlighted, "\n") {
		if plainText(line) == "" {
			line += " "
		}
		b.WriteString(`<span class="line">` + line + "</span>")
	}
	return b.String()
}

// fontSize returns the largest font size up to maxCodeSizePt that fits the widest line on the page.
func fontSize(lines []string, minSize float64) float64 {
	columns := 1
	for _, line := range lines {
		columns = max(columns, displayWidth(line))
	}
	return max(minSize, min(maxCodeSizePt, contentWidthPt/(float64(columns)*monoCharWidth)))
}

func displayWidth(line string) int {
	width := 0
	for _, c := range line {
		if c == '\t' {
			width += tabWidth - width%tabWidth
			continue
		}
		width++
	}
	return width
}

func (r *renderer) inline(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		out, n := r.inlineToken(s, i)
		if n == 0 {
			_, size := utf8.DecodeRuneInString(s[i:])
			out, n = html.EscapeString(s[i:i+size]), size
		}
		b.WriteString(out)
		i += n
	}
	return b.String()
}

// inlineToken returns the HTML of the inline element at s[i:] and its length, or zero when there is none.
func (r *renderer) inlineToken(s string, i int) (string, int) {
	switch s[i] {
	case '\\':
		return escapedChar(s, i)
	case '`':
		if code, n := codeSpan(s[i:]); n > 0 {
			return "<code>" + html.EscapeString(code) + "</code>", n
		}
	case '!':
		if text, dest, n := parseLink(s[i+1:]); n > 0 {
			return `<img src="` + html.EscapeString(r.link(dest)) + `" alt="` + html.EscapeString(text) + `">`, n + 1
		}
	case '[':
		return r.anchor(s[i:])
	case '*', '_':
		return r.emphasized(s, i)
	case '"', '\'':
		return smartQuote(s, i), 1
	}
	return "", 0
}

func escapedChar(s string, i int) (string, int) {
	if i+1 < len(s) && unicode.IsPunct(rune(s[i+1])) {
		return html.EscapeString(s[i+1 : i+2]), 2
	}
	return "", 0
}

func (r *renderer) anchor(s string) (string, int) {
	text, dest, n := parseLink(s)
	if n == 0 {
		return "", 0
	}

	target := r.link(dest)
	class := "external"
	if strings.HasPrefix(target, "#") {
		class = "internal"
	}
	return `<a class="` + class + `" href="` + html.EscapeString(target) + `">` + r.inline(text) + "</a>", n
}

func (r *renderer) emphasized(s string, i int) (string, int) {
	inner, run, n := emphasis(s, i)
	if n == 0 {
		return "", 0
	}

	tag := "em"
	if run == 2 {
		tag = "strong"
	}
	return fmt.Sprintf("<%s>%s</%s>", tag, r.inline(inner), tag), n
}

func (r *renderer) link(dest string) string {
	if strings.HasPrefix(dest, "#") && r.idPrefix != "" {
		return "#" + r.idPrefix + strings.TrimPrefix(dest, "#")
	}
	return r.resolve(r.dir, dest)
}

// codeSpan returns the content of the code span at the start of s and its length, or zero when there is none.
func codeSpan(s string) (string, int) {
	run := len(s) - len(strings.TrimLeft(s, "`"))
	end := strings.Index(s[run:], strings.Repeat("`", run))
	if end < 0 {
		return "", 0
	}
	code := s[run : run+end]
	if len(code) > 1 && code[0] == ' ' && code[len(code)-1] == ' ' {
		code = code[1 : len(code)-1]
	}
	return code, run + end + run
}

// parseLink parses [text](dest) at the start of s and returns its parts and length, or zero when there is none.
func parseLink(s string) (string, string, int) {
	if !strings.HasPrefix(s, "[") {
		return "", "", 0
	}
	closeText := matching(s, 0, '[', ']')
	if closeText < 0 || closeText+1 >= len(s) || s[closeText+1] != '(' {
		return "", "", 0
	}
	closeDest := matching(s, closeText+1, '(', ')')
	if closeDest < 0 {
		return "", "", 0
	}
	return s[1:closeText], strings.TrimSpace(s[closeText+2 : closeDest]), closeDest + 1
}

func matching(s string, start int, open, closing byte) int {
	depth := 0
	for i := start; i < len(s); i++ {
		switch s[i] {
		case '`':
			if _, n := codeSpan(s[i:]); n > 0 {
				i += n - 1
			}
		case '\\':
			i++
		case open:
			depth++
		case closing:
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// emphasis parses *text*, _text_, **text**, or __text__ at s[i:] and returns the inner text, the delimiter run, and the length.
func emphasis(s string, i int) (string, int, int) {
	run := 1
	if i+1 < len(s) && s[i+1] == s[i] {
		run = 2
	}
	start := i + run
	if start >= len(s) || s[start] == ' ' || (i > 0 && isWordByte(s[i-1])) {
		return "", 0, 0
	}

	end := closingDelimiter(s, start, s[i:start])
	if end < 0 {
		return "", 0, 0
	}
	return s[start:end], run, end + run - i
}

func closingDelimiter(s string, start int, delimiter string) int {
	for k := start + 1; k+len(delimiter) <= len(s); k++ {
		if s[k] == '`' {
			if _, n := codeSpan(s[k:]); n > 0 {
				k += n - 1
				continue
			}
		}
		after := k + len(delimiter)
		if s[k:after] == delimiter && s[k-1] != ' ' && (after == len(s) || (s[after] != delimiter[0] && !isWordByte(s[after]))) {
			return k
		}
	}
	return -1
}

func isWordByte(c byte) bool {
	return c == '_' || c >= utf8.RuneSelf || unicode.IsLetter(rune(c)) || unicode.IsDigit(rune(c))
}

func smartQuote(s string, i int) string {
	opening := i == 0 || strings.ContainsRune(" \t([{-/", rune(s[i-1]))
	switch {
	case s[i] == '"' && opening:
		return "“"
	case s[i] == '"':
		return "”"
	case opening:
		return "‘"
	default:
		return "’"
	}
}

func plainText(htmlText string) string {
	return html.UnescapeString(tagRe.ReplaceAllString(htmlText, ""))
}

func slugify(title string) string {
	var b strings.Builder
	dash := false
	for _, c := range strings.ToLower(title) {
		if c >= utf8.RuneSelf || (!unicode.IsLetter(c) && !unicode.IsDigit(c)) {
			dash = true
			continue
		}
		if dash && b.Len() > 0 {
			b.WriteByte('-')
		}
		dash = false
		b.WriteRune(c)
	}
	return b.String()
}

func indentOf(line string) int {
	return displayWidth(line[:len(line)-len(strings.TrimLeft(line, " \t"))])
}

func nextNonBlank(lines []string, i int) int {
	for j := i + 1; j < len(lines); j++ {
		if strings.TrimSpace(lines[j]) != "" {
			return j
		}
	}
	return -1
}
