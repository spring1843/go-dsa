// Package book renders go-dsa as an HTML book and prints it to PDF.
package book

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/spring1843/go-dsa/.github/cmd/pkg/problems"
)

const (
	bookTitle    = "Data Structures and Algorithms in Go"
	bookSubtitle = "An open source tool for learning and rehearsing data structures and algorithms in Go."
	repoURL      = "https://github.com/spring1843/go-dsa"
	mainBranch   = "main"
	logoPath     = ".github/assets/go-dsa-social.png"
	pagePrefix   = "ch-"
	pagePending  = "000"
	sectionLevel = 2
)

type (
	part struct {
		Label string
		Title string
	}
	tocEntry struct {
		Class  string
		Number string
		Title  string
		Target string
		Page   string
	}
	chapter struct {
		ID     string
		Number string
		Title  string
		Part   *part
		PartID string
		Body   template.HTML
	}
	bookData struct {
		Title        string
		Subtitle     string
		Edition      string
		Built        string
		Repo         string
		Logo         template.URL
		CSS          template.CSS
		PageCSS      template.CSS
		TOC          []tocEntry
		Chapters     []chapter
		PagesPending bool
	}
	source struct {
		ID       string
		Dir      string
		Markdown string
		Numbered bool
	}
)

var (
	//go:embed assets/book.css
	bookCSS string
	//go:embed assets/book.html.tmpl
	bookHTML string

	bookTemplate = template.Must(template.New("book").Parse(bookHTML))

	partsBySection = map[string]*part{
		"array":     {Label: "Part I", Title: "Data Structures"},
		"recursion": {Label: "Part II", Title: "Algorithms"},
	}

	rehearsalLineRe = regexp.MustCompile(`[*-] \[([^\]]+)\]\(\./([^)]+)\), \[Solution\]\(\./([^)]+)\)`)
)

// Config configures how the book is built.
type Config struct {
	// Dir is the root directory of the repository.
	Dir string
	// Version is the release version, such as refs/tags/v1.0.0, or empty for the main branch.
	Version string
}

// BuildHTML returns the book as one HTML document, with the page numbers of its table of contents
// taken from pages, a map of element ID to page number. A nil map leaves room for the page numbers.
func BuildHTML(conf *Config, pages map[string]int) (string, error) {
	problemLinks, err := problemTargets(conf.Dir)
	if err != nil {
		return "", err
	}

	sources, err := readSources(conf)
	if err != nil {
		return "", err
	}

	data, err := newBookData(conf, pages == nil)
	if err != nil {
		return "", err
	}
	resolve := linkResolver(conf.Version, problemLinks)

	ids := map[string]int{}
	var pageCSS strings.Builder
	chapterNumber := 0
	for _, src := range sources {
		number := ""
		if src.Numbered {
			chapterNumber++
			number = strconv.Itoa(chapterNumber)
		}
		prefix := src.Dir
		if prefix == "" {
			prefix = strings.TrimPrefix(src.ID, pagePrefix)
		}
		pageCSS.WriteString(data.addChapter(src, number, newRenderer(src.Dir, prefix+"-", ids, resolve)))
	}

	for i, entry := range data.TOC {
		data.TOC[i].Page = pagePending
		if page, ok := pages[entry.Target]; ok {
			data.TOC[i].Page = strconv.Itoa(page)
		}
	}
	data.PageCSS = template.CSS(pageCSS.String()) //nolint:gosec // Built from escaped chapter titles.

	var out bytes.Buffer
	if err := bookTemplate.Execute(&out, data); err != nil {
		return "", fmt.Errorf("error executing book template: %w", err)
	}
	return out.String(), nil
}

func newBookData(conf *Config, pagesPending bool) (*bookData, error) {
	logo, err := fs.ReadFile(os.DirFS(conf.Dir), logoPath)
	if err != nil {
		return nil, fmt.Errorf("error reading logo: %w", err)
	}

	data := &bookData{
		Title:        bookTitle,
		Subtitle:     bookSubtitle,
		Edition:      edition(conf.Version),
		Built:        time.Now().Format("January 2, 2006"),
		Repo:         strings.TrimPrefix(repoURL, "https://"),
		Logo:         template.URL("data:image/png;base64," + base64.StdEncoding.EncodeToString(logo)), //nolint:gosec // The logo is a PNG from this repository.
		CSS:          template.CSS(bookCSS),                                                            //nolint:gosec // The style sheet is embedded from this package.
		PageCSS:      "",
		TOC:          nil,
		Chapters:     nil,
		PagesPending: pagesPending,
	}
	return data, nil
}

// addChapter renders a chapter, adds it, its sections, and its problems to the book, and returns the CSS of its pages.
func (b *bookData) addChapter(src source, number string, r *renderer) string {
	r.render(src.Markdown)
	ch := chapter{
		ID:     src.ID,
		Number: number,
		Title:  r.title,
		Part:   nil,
		PartID: "",
		Body:   template.HTML(r.out.String()), //nolint:gosec // Rendered from Markdown in this repository.
	}

	if p, ok := partsBySection[src.Dir]; ok {
		ch.Part, ch.PartID = p, "part-"+slugify(p.Title)
		b.TOC = append(b.TOC, tocEntry{Class: "part", Number: p.Label, Title: p.Title, Target: ch.PartID, Page: ""})
	}
	b.Chapters = append(b.Chapters, ch)

	b.TOC = append(b.TOC, tocEntry{Class: "chapter", Number: ch.Number, Title: ch.Title, Target: ch.ID, Page: ""})
	for _, h := range r.headings {
		switch {
		case h.Level == sectionLevel:
			b.TOC = append(b.TOC, tocEntry{Class: "section", Number: "", Title: h.Title, Target: h.ID, Page: ""})
		case h.Problem:
			b.TOC = append(b.TOC, tocEntry{Class: "problem", Number: "", Title: h.Title, Target: h.ID, Page: ""})
		}
	}

	running := ch.Title
	if ch.Number != "" {
		running = "Chapter " + ch.Number + " · " + ch.Title
	}
	return "#" + ch.ID + " { page: " + ch.ID + "; }\n@page " + ch.ID + ` { @top-center { content: "` + cssString(running) + `"; } }` + "\n"
}

func readSources(conf *Config) ([]source, error) {
	sources := make([]source, 0, len(problems.OrderedSections)+2)
	for _, front := range []struct {
		file     string
		numbered bool
	}{{"preface.md", false}, {"complexity.md", true}} {
		content, err := fs.ReadFile(os.DirFS(conf.Dir), front.file)
		if err != nil {
			return nil, fmt.Errorf("error reading %s: %w", front.file, err)
		}
		sources = append(sources, source{
			ID:       pagePrefix + strings.TrimSuffix(front.file, ".md"),
			Dir:      "",
			Markdown: string(content),
			Numbered: front.numbered,
		})
	}

	for _, section := range problems.OrderedSections {
		content, err := problems.ParseSection(&problems.ParseConf{
			Dir:                    conf.Dir,
			Section:                section,
			ReplacePackageWithMain: true,
			ReplaceWithLiveLinks:   false,
			Version:                conf.Version,
		})
		if err != nil {
			return nil, fmt.Errorf("error parsing section %s: %w", section, err)
		}
		sources = append(sources, source{ID: pagePrefix + section, Dir: section, Markdown: content, Numbered: true})
	}
	return sources, nil
}

// problemTargets maps the test and solution file of every problem to its heading in the book.
func problemTargets(dir string) (map[string]string, error) {
	targets := map[string]string{}
	for _, section := range problems.OrderedSections {
		content, err := fs.ReadFile(os.DirFS(dir), path.Join(section, "README.md"))
		if err != nil {
			return nil, fmt.Errorf("error reading %s README.md: %w", section, err)
		}
		for _, m := range rehearsalLineRe.FindAllStringSubmatch(string(content), -1) {
			slug := slugify(plainText(newRenderer("", "", nil, nil).inline(m[1])))
			targets[path.Join(section, m[2])] = "#" + section + "-problem-" + slug
			targets[path.Join(section, m[3])] = "#" + section + "-solution-" + slug
		}
	}
	return targets, nil
}

// linkResolver returns a function that turns a relative link in a Markdown file into a link inside
// the book when the target is part of the book, or into a link to the repository otherwise.
func linkResolver(version string, problemLinks map[string]string) func(dir, dest string) string {
	ref := version
	if ref == "" {
		ref = mainBranch
	}

	return func(dir, dest string) string {
		if dest == "" || strings.HasPrefix(dest, "#") || strings.Contains(dest, "://") || strings.HasPrefix(dest, "mailto:") {
			return dest
		}

		target, fragment, _ := strings.Cut(dest, "#")
		resolved := strings.TrimSuffix(path.Clean(path.Join(dir, target)), "/README.md")
		if strings.HasPrefix(resolved, "..") {
			return dest
		}
		if anchor := bookAnchor(resolved, problemLinks); anchor != "" {
			return anchor
		}

		link := repoURL + "/tree/" + ref + "/" + resolved
		if fragment != "" {
			link += "#" + fragment
		}
		return link
	}
}

// bookAnchor returns the anchor in the book for a path in the repository, or empty when the book does not include it.
func bookAnchor(resolved string, problemLinks map[string]string) string {
	switch {
	case slices.Contains(problems.OrderedSections, resolved):
		return "#" + pagePrefix + resolved
	case resolved == "preface.md" || resolved == "complexity.md":
		return "#" + pagePrefix + strings.TrimSuffix(resolved, ".md")
	}
	return problemLinks[resolved]
}

func edition(version string) string {
	version = strings.TrimPrefix(version, "refs/tags/")
	if version == "" {
		return "Edition from the main branch"
	}
	return "Version " + strings.TrimPrefix(version, "v")
}

func cssString(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", " ").Replace(s)
}
