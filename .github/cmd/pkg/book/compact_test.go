package book

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"io"
	"maps"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var (
	startXRefTestRe = regexp.MustCompile(`startxref\n(\d+)\n%%EOF\n$`)
	lengthTestRe    = regexp.MustCompile(`/Length (\d+)`)
	firstTestRe     = regexp.MustCompile(`/First (\d+)`)
)

func TestCompactPDF(t *testing.T) {
	objects := map[int]string{
		1: "<</Type /Catalog /Pages 2 0 R>>",
		2: "<</Type /Pages /Kids [3 0 R] /Count 1>>",
		3: "<</Type /Page /Contents 4 0 R>>",
		4: "<</Length 9>>\nstream\nendobj ab\nendstream",
	}
	for id := 5; id <= 150; id++ {
		objects[id] = "(object " + strconv.Itoa(id) + ")"
	}
	withTrailer := bytes.Replace(testPDF(objects), []byte("/Root 1 0 R"), []byte("/Root 1 0 R /Info 5 0 R /ID [<ab><cd>]"), 1)

	tests := []struct {
		pdf         []byte
		trailer     []string
		expectedErr error
	}{
		{[]byte(""), nil, ErrInvalidPDF},
		{bytes.Replace(testPDF(map[int]string{1: "<<>>"}), []byte("/Root 1 0 R"), nil, 1), nil, ErrInvalidPDF},
		{bytes.Replace(testPDF(map[int]string{1: "<<>>", 2: "<<>>"}), []byte("2 0 obj"), []byte("2 1 obj"), 1), nil, ErrInvalidPDF},
		{testPDF(objects), []string{"/Root 1 0 R"}, nil},
		{withTrailer, []string{"/Root 1 0 R /Info 5 0 R /ID [<ab><cd>]"}, nil},
	}

	for i, test := range tests {
		got, err := compactPDF(test.pdf)
		if !errors.Is(err, test.expectedErr) {
			t.Fatalf("Failed test case #%d. Want error %v got %v", i, test.expectedErr, err)
		}
		if err != nil {
			continue
		}
		if !bytes.HasPrefix(got, []byte("%PDF-1.5\n")) {
			t.Fatalf("Failed test case #%d. Want a PDF 1.5 header got %q", i, got[:9])
		}
		read, trailer := readCompactPDF(t, i, got)
		if !maps.Equal(read, objects) {
			t.Fatalf("Failed test case #%d. Want %#v got %#v", i, objects, read)
		}
		for _, want := range test.trailer {
			if !strings.Contains(trailer, want) {
				t.Fatalf("Failed test case #%d. Want the trailer to contain %q got %q", i, want, trailer)
			}
		}
	}
}

// readCompactPDF reads every object of a PDF with a cross-reference stream, except the object
// streams and the cross-reference stream, and returns them with the dictionary of the cross-reference stream.
func readCompactPDF(t *testing.T, i int, data []byte) (map[int]string, string) {
	t.Helper()
	start := startXRefTestRe.FindSubmatch(data)
	if start == nil {
		t.Fatalf("Failed test case #%d. No startxref", i)
	}
	offset := number(t, i, string(start[1]))
	trailer, table := readStream(t, i, data[offset:])

	objects := map[int]string{}
	objectStreams := map[int][]byte{}
	for id := range len(table) / 7 {
		entry := table[id*7 : id*7+7]
		field2, field3 := int(binary.BigEndian.Uint32(entry[1:5])), int(binary.BigEndian.Uint16(entry[5:7]))
		switch entry[0] {
		case xrefOffset:
			object := data[field2:]
			from := 0
			if stream := bytes.Index(object, []byte("stream\n")); stream >= 0 && stream < bytes.Index(object, []byte("\nendobj")) {
				from = bytes.Index(object, []byte("\nendstream"))
			}
			body := object[bytes.Index(object, []byte("obj"))+3 : from+bytes.Index(object[from:], []byte("\nendobj"))]
			if !bytes.Contains(body, []byte("/ObjStm")) && !bytes.Contains(body, []byte("/XRef")) {
				objects[id] = string(bytes.TrimSpace(body))
			}
		case xrefPacked:
			if objectStreams[field2] == nil {
				objectStreams[field2] = data[binary.BigEndian.Uint32(table[field2*7+1:field2*7+5]):]
			}
			objects[id] = packedBody(t, i, objectStreams[field2], field3)
		}
	}
	return objects, trailer
}

// packedBody returns the object at the given index of an object stream.
func packedBody(t *testing.T, i int, object []byte, index int) string {
	t.Helper()
	dict, content := readStream(t, i, object)
	first := number(t, i, firstTestRe.FindStringSubmatch(dict)[1])
	fields := strings.Fields(string(content[:first]))
	begin := number(t, i, fields[index*2+1])
	end := len(content) - first
	if index*2+3 < len(fields) {
		end = number(t, i, fields[index*2+3])
	}
	return strings.TrimSpace(string(content[first+begin : first+end]))
}

// readStream returns the dictionary and the decompressed content of the stream object at the start of data.
func readStream(t *testing.T, i int, data []byte) (string, []byte) {
	t.Helper()
	dict, rest, _ := bytes.Cut(data, []byte("stream\n"))
	length := number(t, i, lengthTestRe.FindStringSubmatch(string(dict))[1])
	r, err := zlib.NewReader(bytes.NewReader(rest[:length]))
	if err != nil {
		t.Fatalf("Failed test case #%d. %v", i, err)
	}
	content, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("Failed test case #%d. %v", i, err)
	}
	return string(dict), content
}

func number(t *testing.T, i int, text string) int {
	t.Helper()
	n, err := strconv.Atoi(text)
	if err != nil {
		t.Fatalf("Failed test case #%d. %v", i, err)
	}
	return n
}
