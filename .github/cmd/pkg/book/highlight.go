package book

import (
	"go/scanner"
	"go/token"
	"html"
	"strings"
)

const (
	stringClass = "str"
	numberClass = "num"
)

var (
	literalClasses = map[token.Token]string{
		token.STRING: stringClass, token.CHAR: stringClass, token.INT: numberClass, token.FLOAT: numberClass, token.IMAG: numberClass,
	}
	predeclaredTypes = map[string]bool{
		"any": true, "bool": true, "byte": true, "comparable": true, "complex64": true, "complex128": true,
		"error": true, "float32": true, "float64": true, "int": true, "int8": true, "int16": true,
		"int32": true, "int64": true, "rune": true, "string": true, "uint": true, "uint8": true,
		"uint16": true, "uint32": true, "uint64": true, "uintptr": true,
	}
	predeclaredConstants = map[string]bool{"true": true, "false": true, "nil": true, "iota": true}
	builtinFunctions     = map[string]bool{
		"append": true, "cap": true, "clear": true, "close": true, "complex": true, "copy": true,
		"delete": true, "imag": true, "len": true, "make": true, "max": true, "min": true, "new": true,
		"panic": true, "print": true, "println": true, "real": true, "recover": true,
	}
)

// highlightGo returns Go source as HTML with each token wrapped in a span that names its kind.
func highlightGo(src string) string {
	fileSet := token.NewFileSet()
	file := fileSet.AddFile("", fileSet.Base(), len(src))

	var s scanner.Scanner
	s.Init(file, []byte(src), func(token.Position, string) {}, scanner.ScanComments)

	var b strings.Builder
	last := 0
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		if tok == token.SEMICOLON && lit == "\n" {
			continue
		}

		start := file.Offset(pos)
		text := lit
		if text == "" {
			text = tok.String()
		}
		end := min(start+len(text), len(src))

		b.WriteString(html.EscapeString(src[last:start]))
		class := tokenClass(tok, src[start:end], strings.HasPrefix(src[end:], "("))
		if class == "" {
			b.WriteString(html.EscapeString(src[start:end]))
		} else {
			for i, part := range strings.Split(src[start:end], "\n") {
				if i > 0 {
					b.WriteString("\n")
				}
				b.WriteString(`<span class="` + class + `">` + html.EscapeString(part) + "</span>")
			}
		}
		last = end
	}
	b.WriteString(html.EscapeString(src[last:]))
	return b.String()
}

func tokenClass(tok token.Token, text string, call bool) string {
	switch {
	case tok == token.COMMENT && strings.HasPrefix(text, "/*"):
		return "doc"
	case tok == token.COMMENT:
		return "com"
	case tok.IsKeyword():
		return "kw"
	case tok == token.IDENT:
		return identClass(text, call)
	}
	return literalClasses[tok]
}

func identClass(name string, call bool) string {
	switch {
	case predeclaredTypes[name]:
		return "typ"
	case predeclaredConstants[name]:
		return "con"
	case call && builtinFunctions[name]:
		return "bi"
	case call:
		return "fn"
	}
	return ""
}
