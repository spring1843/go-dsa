package book

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestDestinationPages(t *testing.T) {
	tests := []struct {
		pdf         []byte
		pages       map[string]int
		expectedErr error
	}{
		{[]byte(""), nil, ErrInvalidPDF},
		{[]byte("startxref\n5\n%%EOF"), nil, ErrInvalidPDF},
		{[]byte("%PDF\nxref\nstartxref\n99999999999999999999\n%%EOF"), nil, ErrInvalidPDF},
		{[]byte("%PDF\nxref\n0 1\nstartxref\n5\n%%EOF"), nil, ErrInvalidPDF},
		{[]byte("%PDF\nxref\n99999999999999999999 1\ntrailer\n<<>>\nstartxref\n5\n%%EOF"), nil, ErrInvalidPDF},
		{bytes.Replace(testPDF(map[int]string{1: "<</Type /Catalog>>"}), []byte("/Root 1 0 R"), nil, 1), nil, ErrInvalidPDF},
		{testPDF(map[int]string{1: "<</Type /Catalog>>"}), nil, ErrInvalidPDF},
		{testPDF(map[int]string{
			1: "<</Type /Catalog /Pages 2 0 R /Dests 3 0 R>>",
			2: "<</Type /Pages>>",
			3: "<<>>",
		}), nil, ErrInvalidPDF},
		{testPDF(map[int]string{
			1: "<</Type /Catalog /Pages 2 0 R /Dests 3 0 R>>",
			2: "<</Type /Pages /Kids [2 0 R]>>",
			3: "<</loop [2 0 R /XYZ 0 0 0]>>",
		}), map[string]int{"loop": 1}, nil},
		{testPDF(map[int]string{
			1: "<</Type /Catalog /Pages 2 0 R /Dests 6 0 R>>",
			2: "<</Type /Pages /Kids [3 0 R 4 0 R 9 0 R]>>",
			3: "<</Type /Page>>",
			4: "<</Type /Pages /Kids [5 0 R]>>",
			5: "<</Type /Page>>\nstream\nbinary",
			6: "<</ch-heap [5 0 R /XYZ 0 0 0]\n/a#2Db#2dc [3 0 R /XYZ 0 0 0]\n/heap-median-in-a-stream [5 0 R /XYZ 0 0 0]\n/missing [7 0 R /XYZ 0 0 0]>>",
		}), map[string]int{"ch-heap": 2, "a-b-c": 1, "heap-median-in-a-stream": 2}, nil},
	}

	for i, test := range tests {
		got, err := destinationPages(test.pdf)
		if !errors.Is(err, test.expectedErr) {
			t.Fatalf("Failed test case #%d. Want error %v got %v", i, test.expectedErr, err)
		}
		if !maps.Equal(got, test.pages) {
			t.Fatalf("Failed test case #%d. Want %#v got %#v", i, test.pages, got)
		}
	}
}

func TestExportPDF(t *testing.T) {
	root := repoRoot(t)
	dir := t.TempDir()
	validPDF := writeFile(t, dir, "valid.pdf", string(testPDF(map[int]string{
		1: "<</Type /Catalog /Pages 2 0 R /Dests 4 0 R>>",
		2: "<</Type /Pages /Kids [3 0 R]>>",
		3: "<</Type /Page>>",
		4: "<</ch-preface [3 0 R /XYZ 0 0 0]>>",
	})))
	invalidPDF := writeFile(t, dir, "invalid.pdf", "not a pdf")
	nonEmptyDir := filepath.Join(dir, "non-empty")
	writeFile(t, nonEmptyDir, "file", "")

	printsValid := fakeChrome(t, "cp "+validPDF+` "$out"`)
	printsInvalid := fakeChrome(t, "cp "+invalidPDF+` "$out"`)
	fails := fakeChrome(t, "echo crashed; exit 1")
	printsNothing := fakeChrome(t, "exit 0")
	printsReadOnly := fakeChrome(t, "cp "+validPDF+` "$out"; chmod 400 "$out"`)
	failsSecondTime := fakeChrome(t, `if [ -e "$out.done" ]; then exit 1; fi; touch "$out.done"; cp `+validPDF+` "$out"`)

	tests := []struct {
		dir         string
		chrome      string
		output      string
		htmlOutput  string
		tocPage     string
		expectedErr error
	}{
		{root, filepath.Join(dir, "missing-chrome"), "a.pdf", "", "", ErrChromeNotFound},
		{dir, printsValid, "b.pdf", "", "", fs.ErrNotExist},
		{root, fails, "c.pdf", "", "", ErrChromeFailed},
		{root, printsNothing, "d.pdf", "", "", fs.ErrNotExist},
		{root, printsValid, nonEmptyDir, "", "", syscall.ENOTEMPTY},
		{root, failsSecondTime, "e.pdf", "", "", ErrChromeFailed},
		{root, printsReadOnly, "j.pdf", "", "", fs.ErrPermission},
		{root, printsValid, "f.pdf", filepath.Join(dir, "missing", "f.html"), "", fs.ErrNotExist},
		{root, printsValid, "g.pdf", "", "", nil},
		{root, printsInvalid, "h.pdf", "h.html", pagePending, nil},
		{root, printsValid, "i.pdf", "i.html", "1", nil},
	}

	for i, test := range tests {
		output := filepath.Join(dir, test.output)
		if filepath.IsAbs(test.output) {
			output = test.output
		}
		htmlOutput := test.htmlOutput
		if htmlOutput != "" && !filepath.IsAbs(htmlOutput) {
			htmlOutput = filepath.Join(dir, htmlOutput)
		}

		opts := &PDFOptions{Output: output, HTMLOutput: htmlOutput, Chrome: test.chrome, NoSandbox: true}
		err := ExportPDF(context.Background(), &Config{Dir: test.dir, Version: ""}, opts)
		if !errors.Is(err, test.expectedErr) {
			t.Fatalf("Failed test case #%d. Want error %v got %v", i, test.expectedErr, err)
		}
		if test.tocPage != "" {
			assertTOCPage(t, i, htmlOutput, test.tocPage)
		}
	}
}

func TestExportPDFTemporaryDirectory(t *testing.T) {
	root := repoRoot(t)
	dir := t.TempDir()
	chrome := fakeChrome(t, "cp "+writeFile(t, dir, "invalid.pdf", "not a pdf")+` "$out"`)
	opts := &PDFOptions{Output: filepath.Join(dir, "book.pdf"), HTMLOutput: "", Chrome: chrome, NoSandbox: false}

	t.Setenv("TMPDIR", filepath.Join(dir, "missing"))
	if err := ExportPDF(context.Background(), &Config{Dir: root, Version: ""}, opts); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Failed test case #0. Want error %v got %v", fs.ErrNotExist, err)
	}

	t.Setenv("TMPDIR", dir)
	removeAll = func(path string) error { return errors.Join(os.RemoveAll(path), fs.ErrPermission) }
	t.Cleanup(func() { removeAll = os.RemoveAll })
	if err := ExportPDF(context.Background(), &Config{Dir: root, Version: ""}, opts); err != nil {
		t.Fatalf("Failed test case #1. Want no error got %v", err)
	}
}

func TestPrintPass(t *testing.T) {
	opts := &PDFOptions{Output: filepath.Join(t.TempDir(), "book.pdf"), HTMLOutput: "", Chrome: "", NoSandbox: false}
	_, _, err := printPass(context.Background(), &Config{Dir: repoRoot(t), Version: ""}, nil, "", filepath.Join(t.TempDir(), "missing"), opts)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Failed test case #0. Want error %v got %v", fs.ErrNotExist, err)
	}
}

func TestFindChrome(t *testing.T) {
	dir := t.TempDir()
	googleChrome := writeExecutable(t, dir, "google-chrome", "#!/bin/sh\n")
	custom := writeExecutable(t, t.TempDir(), "my-chrome", "#!/bin/sh\n")

	tests := []struct {
		path        string
		env         string
		found       string
		expectedErr error
	}{
		{filepath.Join(dir, "missing"), "", "", ErrChromeNotFound},
		{custom, "", custom, nil},
		{"", custom, custom, nil},
		{"", "", googleChrome, nil},
	}

	t.Setenv("PATH", dir)
	for i, test := range tests {
		t.Setenv("CHROME_PATH", test.env)
		got, err := FindChrome(test.path)
		if !errors.Is(err, test.expectedErr) {
			t.Fatalf("Failed test case #%d. Want error %v got %v", i, test.expectedErr, err)
		}
		if got != test.found {
			t.Fatalf("Failed test case #%d. Want %q got %q", i, test.found, got)
		}
	}
}

// testPDF returns a PDF with the given objects and a cross-reference table that points to them.
func testPDF(objects map[int]string) []byte {
	var b strings.Builder
	b.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects)+1)
	for id := 1; id <= len(objects); id++ {
		offsets[id] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", id, objects[id])
	}

	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for id := 1; id <= len(objects); id++ {
		fmt.Fprintf(&b, "%010d 00000 n \n", offsets[id])
	}
	fmt.Fprintf(&b, "trailer\n<</Size %d /Root 1 0 R>>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return []byte(b.String())
}

// fakeChrome returns the path of a script that stands in for Chrome. The script sets $out to the
// value of --print-to-pdf and then runs body.
func fakeChrome(t *testing.T, body string) string {
	t.Helper()
	script := "#!/bin/sh\nfor arg; do case \"$arg\" in --print-to-pdf=*) out=\"${arg#--print-to-pdf=}\";; esac; done\n" + body + "\n"
	return writeExecutable(t, t.TempDir(), "chrome", script)
}

func writeExecutable(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := writeFile(t, dir, name, content)
	if err := os.Chmod(path, 0o700); err != nil { //nolint:gosec // G302: the test stands in for Chrome, so it must be executable.
		t.Fatal(err)
	}
	return path
}

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func assertTOCPage(t *testing.T, i int, htmlPath, page string) {
	t.Helper()
	document, err := fs.ReadFile(os.DirFS(filepath.Dir(htmlPath)), filepath.Base(htmlPath))
	if err != nil {
		t.Fatalf("Failed test case #%d. %v", i, err)
	}
	if want := `<a href="#ch-preface">` + `<span class="toc-text">Preface</span><span class="toc-leader"></span><span class="toc-page">` + page + "</span>"; !strings.Contains(string(document), want) {
		t.Fatalf("Failed test case #%d. Want the contents to contain %q", i, want)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../../../..")
	if err != nil {
		t.Fatal(err)
	}
	return root
}
