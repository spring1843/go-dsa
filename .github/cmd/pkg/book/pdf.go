package book

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// PDFOptions configures how the book is printed to PDF.
type PDFOptions struct {
	// Output is the path of the PDF file to write.
	Output string
	// HTMLOutput is an optional path to also write the final HTML to.
	HTMLOutput string
	// Chrome is the path to a Chrome or Chromium executable, or empty to find one.
	Chrome string
	// NoSandbox disables the Chrome sandbox, which some CI containers require.
	NoSandbox bool
}

const maxPageTreeDepth = 32

var (
	// ErrChromeNotFound occurs when no Chrome or Chromium executable can be found.
	ErrChromeNotFound = errors.New("chrome or chromium not found, install one or pass its path with --chrome")
	// ErrChromeFailed occurs when Chrome exits with an error while printing the book.
	ErrChromeFailed = errors.New("chrome failed to print the pdf")
	// ErrInvalidPDF occurs when the page numbers cannot be read from a PDF file.
	ErrInvalidPDF = errors.New("invalid pdf")

	chromeCandidates = []string{
		"google-chrome",
		"google-chrome-stable",
		"chromium",
		"chromium-browser",
		"chrome",
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/Applications/Chromium.app/Contents/MacOS/Chromium",
	}

	startXRefRe  = regexp.MustCompile(`startxref\s+(\d+)\s+%%EOF\s*$`)
	subsectionRe = regexp.MustCompile(`^(\d+) (\d+)$`)
	entryRe      = regexp.MustCompile(`^(\d{10}) (\d{5}) ([nf])$`)
	rootRe       = regexp.MustCompile(`/Root (\d+) 0 R`)
	pagesRe      = regexp.MustCompile(`/Pages (\d+) 0 R`)
	destsRe      = regexp.MustCompile(`/Dests (\d+) 0 R`)
	kidsRe       = regexp.MustCompile(`/Kids\s*\[([^\]]*)\]`)
	refRe        = regexp.MustCompile(`(\d+) 0 R`)
	pagesTypeRe  = regexp.MustCompile(`/Type\s*/Pages\b`)
	destRe       = regexp.MustCompile(`/([^\s/\[\]<>()]+)\s*\[\s*(\d+) 0 R`)
	nameEscapeRe = regexp.MustCompile(`#([0-9A-Fa-f]{2})`)
	streamRe     = regexp.MustCompile(`>>\s*stream\r?\n`)
)

// pdfFile is a PDF file with a classic cross-reference table, as Chrome writes it.
type pdfFile struct {
	data    []byte
	offsets map[string]int
	trailer string
	xref    int
}

// removeAll removes the temporary directory of an export. Tests replace it to simulate a failure.
var removeAll = os.RemoveAll

// ExportPDF builds the book and prints it to a PDF file with headless Chrome. It prints twice: the
// first time to find the page of each heading, and the second time with those pages in the contents.
func ExportPDF(ctx context.Context, conf *Config, opts *PDFOptions) error {
	chrome, err := FindChrome(opts.Chrome)
	if err != nil {
		return err
	}

	tmpDir, err := os.MkdirTemp("", "go-dsa-pdf-")
	if err != nil {
		return fmt.Errorf("error creating temporary directory: %w", err)
	}
	defer func() {
		if removeErr := removeAll(tmpDir); removeErr != nil {
			log.Printf("Error removing temporary directory: %s", removeErr)
		}
	}()

	document, pdf, err := printPass(ctx, conf, nil, chrome, tmpDir, opts)
	if err != nil {
		return err
	}

	pages, err := destinationPages(pdf)
	if err != nil {
		log.Printf("Leaving page numbers out of the contents: %s", err)
	} else if document, pdf, err = printPass(ctx, conf, pages, chrome, tmpDir, opts); err != nil {
		return err
	}

	if err := writeCompact(opts.Output, pdf); err != nil {
		return err
	}

	if opts.HTMLOutput == "" {
		return nil
	}
	if err := os.WriteFile(opts.HTMLOutput, []byte(document), 0o600); err != nil {
		return fmt.Errorf("error writing html: %w", err)
	}
	return nil
}

// writeCompact writes the PDF to the output with its objects packed into compressed object streams,
// or leaves the output as Chrome wrote it when the PDF cannot be read.
func writeCompact(output string, pdf []byte) error {
	compact, err := compactPDF(pdf)
	if err != nil {
		log.Printf("Leaving the PDF uncompressed: %s", err)
		return nil
	}
	if err := os.WriteFile(output, compact, 0o600); err != nil {
		return fmt.Errorf("error writing compressed pdf: %w", err)
	}
	return nil
}

// printPass builds the book with the given page numbers, prints it to the output, and returns its HTML and PDF.
func printPass(ctx context.Context, conf *Config, pages map[string]int, chrome, tmpDir string, opts *PDFOptions) (string, []byte, error) {
	document, err := BuildHTML(conf, pages)
	if err != nil {
		return "", nil, err
	}

	htmlPath := filepath.Join(tmpDir, "go-dsa.html")
	if err = os.WriteFile(htmlPath, []byte(document), 0o600); err != nil {
		return "", nil, fmt.Errorf("error writing html: %w", err)
	}

	pdf, err := printPDF(ctx, chrome, htmlPath, opts.Output, tmpDir, opts.NoSandbox)
	return document, pdf, err
}

// FindChrome returns path when it is set, or else the first Chrome or Chromium executable that is found.
func FindChrome(path string) (string, error) {
	candidates := chromeCandidates
	if path != "" {
		candidates = []string{path}
	} else if env := os.Getenv("CHROME_PATH"); env != "" {
		candidates = []string{env}
	}

	for _, candidate := range candidates {
		if found, err := exec.LookPath(candidate); err == nil {
			return found, nil
		}
	}
	return "", ErrChromeNotFound
}

// printPDF prints the HTML file to the output with Chrome and returns the PDF that Chrome wrote.
func printPDF(ctx context.Context, chrome, htmlPath, output, tmpDir string, noSandbox bool) ([]byte, error) {
	args := []string{
		"--headless",
		"--disable-gpu",
		"--disable-extensions",
		"--no-first-run",
		"--no-default-browser-check",
		"--user-data-dir=" + filepath.Join(tmpDir, "profile"),
		"--no-pdf-header-footer",
		"--generate-pdf-document-outline",
		"--print-to-pdf=" + output,
	}
	if noSandbox {
		args = append(args, "--no-sandbox")
	}
	args = append(args, "file://"+strings.ReplaceAll(filepath.ToSlash(htmlPath), " ", "%20"))

	if err := os.Remove(output); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("error removing old pdf: %w", err)
	}
	if out, err := exec.CommandContext(ctx, chrome, args...).CombinedOutput(); err != nil { //nolint:gosec // G204: the executable is chosen by the person running the command.
		return nil, fmt.Errorf("%w: %s: %w\n%s", ErrChromeFailed, chrome, err, out)
	}

	pdf, err := os.ReadFile(output) //nolint:gosec // G304: the path is the output that the person running the command chose.
	if err != nil {
		return nil, fmt.Errorf("chrome did not write the pdf: %w", err)
	}
	return pdf, nil
}

// destinationPages reads the named destinations of a PDF written by Chrome and returns the page
// number of each one. Chrome names a destination after the ID of the element that a link points to.
func destinationPages(data []byte) (map[string]int, error) {
	pdf, err := readXRef(data)
	if err != nil {
		return nil, err
	}

	root := rootRe.FindStringSubmatch(pdf.trailer)
	if root == nil {
		return nil, fmt.Errorf("%w: no root in trailer", ErrInvalidPDF)
	}
	catalog := pdf.object(root[1])
	pagesRef, destsRef := pagesRe.FindStringSubmatch(catalog), destsRe.FindStringSubmatch(catalog)
	if pagesRef == nil || destsRef == nil {
		return nil, fmt.Errorf("%w: no pages or destinations in catalog", ErrInvalidPDF)
	}

	pageNumbers := map[string]int{}
	pdf.numberPages(pagesRef[1], 0, pageNumbers)

	pages := map[string]int{}
	for _, dest := range destRe.FindAllStringSubmatch(pdf.object(destsRef[1]), -1) {
		if page, ok := pageNumbers[dest[2]]; ok {
			pages[nameEscapeRe.ReplaceAllStringFunc(dest[1], unescapeName)] = page
		}
	}
	if len(pages) == 0 {
		return nil, fmt.Errorf("%w: no named destinations", ErrInvalidPDF)
	}
	return pages, nil
}

// numberPages walks the page tree from the node with the given ID and numbers each page in order.
func (p *pdfFile) numberPages(id string, depth int, pageNumbers map[string]int) {
	node := p.object(id)
	if depth > maxPageTreeDepth || !pagesTypeRe.MatchString(node) {
		pageNumbers[id] = len(pageNumbers) + 1
		return
	}

	kids := kidsRe.FindStringSubmatch(node)
	if kids == nil {
		return
	}
	for _, kid := range refRe.FindAllStringSubmatch(kids[1], -1) {
		p.numberPages(kid[1], depth+1, pageNumbers)
	}
}

// object returns the dictionary of the object with the given ID, without its stream.
func (p *pdfFile) object(id string) string {
	offset, ok := p.offsets[id]
	if !ok || offset >= len(p.data) {
		return ""
	}

	body := p.data[offset:]
	if end := bytes.Index(body, []byte("endobj")); end >= 0 {
		body = body[:end]
	}
	if loc := streamRe.FindIndex(body); loc != nil {
		body = body[:loc[0]+2]
	}
	return string(body)
}

// unescapeName decodes a #xx escape in a PDF name, which nameEscapeRe guarantees has two hex digits.
func unescapeName(escaped string) string {
	return string(rune(hexValue(escaped[1])<<4 | hexValue(escaped[2])))
}

func hexValue(digit byte) byte {
	switch {
	case digit >= 'a':
		return digit - 'a' + 10
	case digit >= 'A':
		return digit - 'A' + 10
	}
	return digit - '0'
}

// readXRef reads the cross-reference table and the trailer of a PDF.
func readXRef(data []byte) (*pdfFile, error) {
	m := startXRefRe.FindSubmatch(data[max(0, len(data)-64):])
	if m == nil {
		return nil, fmt.Errorf("%w: no startxref", ErrInvalidPDF)
	}
	start, err := strconv.Atoi(string(m[1]))
	if err != nil || start >= len(data) || !bytes.HasPrefix(data[start:], []byte("xref")) {
		return nil, fmt.Errorf("%w: no cross-reference table at %s", ErrInvalidPDF, m[1])
	}

	table, trailer, found := strings.Cut(string(data[start:]), "trailer")
	if !found {
		return nil, fmt.Errorf("%w: no trailer", ErrInvalidPDF)
	}

	offsets, err := readOffsets(table)
	if err != nil {
		return nil, err
	}
	return &pdfFile{data: data, offsets: offsets, trailer: trailer, xref: start}, nil
}

// readOffsets returns the byte offset of each object that is in use in a cross-reference table.
func readOffsets(table string) (map[string]int, error) {
	offsets := map[string]int{}
	id := 0
	for line := range strings.Lines(table) {
		line = strings.TrimSpace(line)
		var err error
		if sub := subsectionRe.FindStringSubmatch(line); sub != nil {
			id, err = strconv.Atoi(sub[1])
		} else if entry := entryRe.FindStringSubmatch(line); entry != nil {
			if entry[3] == "n" {
				offsets[strconv.Itoa(id)], err = strconv.Atoi(entry[1])
			}
			id++
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidPDF, err)
		}
	}
	return offsets, nil
}
