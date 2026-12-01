package book

import (
	"errors"
	"fmt"
	"maps"
	"strings"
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
		{testPDF(map[int]string{1: "<</Type /Catalog>>"}), nil, ErrInvalidPDF},
		{testPDF(map[int]string{
			1: "<</Type /Catalog /Pages 2 0 R /Dests 6 0 R>>",
			2: "<</Type /Pages /Kids [3 0 R 4 0 R]>>",
			3: "<</Type /Page>>",
			4: "<</Type /Pages /Kids [5 0 R]>>",
			5: "<</Type /Page>>\nstream\nbinary",
			6: "<</ch-heap [5 0 R /XYZ 0 0 0]\n/a#2Db [3 0 R /XYZ 0 0 0]\n/heap-median-in-a-stream [5 0 R /XYZ 0 0 0]>>",
		}), map[string]int{"ch-heap": 2, "a-b": 1, "heap-median-in-a-stream": 2}, nil},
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
