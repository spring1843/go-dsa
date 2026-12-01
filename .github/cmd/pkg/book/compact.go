package book

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
)

// objectsPerStream is how many objects are packed into each object stream, as qpdf does by default.
const objectsPerStream = 100

// xrefEntry types of a cross-reference stream.
const (
	xrefFree = iota
	xrefOffset
	xrefPacked
)

var (
	objectHeaderRe = regexp.MustCompile(`^(\d+) (\d+) obj\s*`)
	infoRe         = regexp.MustCompile(`/Info (\d+) 0 R`)
	fileIDRe       = regexp.MustCompile(`/ID\s*\[[^\]]*\]`)
)

type (
	// xrefEntry is one row of a cross-reference stream.
	xrefEntry struct {
		kind   byte
		field2 uint32
		field3 uint16
	}
	packedObject struct {
		id   int
		body []byte
	}
)

// compactPDF packs the objects of a PDF written by Chrome into compressed object streams. Chrome
// writes the tagged structure of the book as uncompressed objects, and they are about half of the
// file. Objects keep their numbers, and streams are copied as they are.
func compactPDF(data []byte) ([]byte, error) {
	pdf, err := readXRef(data)
	if err != nil {
		return nil, err
	}
	root := rootRe.FindStringSubmatch(pdf.trailer)
	if root == nil {
		return nil, fmt.Errorf("%w: no root in trailer", ErrInvalidPDF)
	}

	var out bytes.Buffer
	out.WriteString("%PDF-1.5\n%\xe2\xe3\xcf\xd3\n")
	entries := map[int]xrefEntry{}
	packed, nextID, err := pdf.copyStreams(&out, entries)
	if err != nil {
		return nil, err
	}

	for chunk := range slices.Chunk(packed, objectsPerStream) {
		writeObjectStream(&out, nextID, chunk, entries)
		nextID++
	}
	writeXRefStream(&out, nextID, entries, xrefTrailer(root[1], pdf.trailer))
	return out.Bytes(), nil
}

// copyStreams copies the stream objects of the PDF to out as they are, and returns the other
// objects to pack with the first object ID that is free.
func (p *pdfFile) copyStreams(out *bytes.Buffer, entries map[int]xrefEntry) ([]packedObject, int, error) {
	byOffset := slices.SortedFunc(maps.Keys(p.offsets), func(a, b string) int { return p.offsets[a] - p.offsets[b] })
	nextID := 1
	var packed []packedObject
	for i, key := range byOffset {
		end := p.xref
		if i+1 < len(byOffset) {
			end = p.offsets[byOffset[i+1]]
		}
		object := p.data[p.offsets[key]:max(end, p.offsets[key])]
		header := objectHeaderRe.FindSubmatch(object)
		id, err := strconv.Atoi(key)
		if err != nil || len(header) != 3 || string(header[1]) != key || string(header[2]) != "0" {
			return nil, 0, fmt.Errorf("%w: object %s is not where the cross-reference table says", ErrInvalidPDF, key)
		}

		nextID = max(nextID, id+1)
		if streamRe.Match(object) {
			entries[id] = xrefEntry{xrefOffset, offset32(out.Len()), 0}
			out.Write(object)
			continue
		}
		body, _, _ := bytes.Cut(object[len(header[0]):], []byte("endobj"))
		packed = append(packed, packedObject{id, bytes.TrimSpace(body)})
	}
	return packed, nextID, nil
}

// writeObjectStream writes the objects as one compressed object stream with the given ID.
func writeObjectStream(out *bytes.Buffer, id int, objects []packedObject, entries map[int]xrefEntry) {
	var index, bodies bytes.Buffer
	for i, object := range objects {
		fmt.Fprintf(&index, "%d %d ", object.id, bodies.Len())
		bodies.Write(object.body)
		bodies.WriteByte('\n')
		entries[object.id] = xrefEntry{xrefPacked, offset32(id), uint16(i)}
	}

	entries[id] = xrefEntry{xrefOffset, offset32(out.Len()), 0}
	content := deflate(append(index.Bytes(), bodies.Bytes()...))
	fmt.Fprintf(out, "%d 0 obj\n<</Type /ObjStm /N %d /First %d /Filter /FlateDecode /Length %d>>\nstream\n", id, len(objects), index.Len(), len(content))
	out.Write(content)
	out.WriteString("\nendstream\nendobj\n")
}

// writeXRefStream writes the cross-reference stream with the given ID and the end of the file.
func writeXRefStream(out *bytes.Buffer, id int, entries map[int]xrefEntry, trailer string) {
	start := out.Len()
	entries[id] = xrefEntry{xrefOffset, offset32(start), 0}
	entries[0] = xrefEntry{xrefFree, 0, 0xffff}

	table := make([]byte, 0, (id+1)*7)
	for i := range id + 1 {
		entry := entries[i]
		table = append(table, entry.kind)
		table = binary.BigEndian.AppendUint32(table, entry.field2)
		table = binary.BigEndian.AppendUint16(table, entry.field3)
	}

	content := deflate(table)
	fmt.Fprintf(out, "%d 0 obj\n<</Type /XRef /Size %d /W [1 4 2]%s /Filter /FlateDecode /Length %d>>\nstream\n", id, id+1, trailer, len(content))
	out.Write(content)
	fmt.Fprintf(out, "\nendstream\nendobj\nstartxref\n%d\n%%%%EOF\n", start)
}

// xrefTrailer returns the trailer entries that the cross-reference stream carries over from the original.
func xrefTrailer(root, trailer string) string {
	entries := " /Root " + root + " 0 R"
	if info := infoRe.FindStringSubmatch(trailer); info != nil {
		entries += " /Info " + info[1] + " 0 R"
	}
	if fileID := fileIDRe.FindString(trailer); fileID != "" {
		entries += " " + fileID
	}
	return entries
}

// offset32 returns an offset or an object ID as a field of a cross-reference stream.
func offset32(n int) uint32 {
	return uint32(n) //nolint:gosec // G115: the book is a few megabytes, far below the 4 GB that a field holds.
}

// deflate compresses data with zlib. Writing to a bytes.Buffer cannot fail, so it ignores the errors.
func deflate(data []byte) []byte {
	var compressed bytes.Buffer
	w := zlib.NewWriter(&compressed)
	_, _ = w.Write(data) //nolint:errcheck // writing to a bytes.Buffer cannot fail.
	_ = w.Close()        //nolint:errcheck // writing to a bytes.Buffer cannot fail.
	return compressed.Bytes()
}
