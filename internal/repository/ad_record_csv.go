// Package repository implements the usecase repositories on top of CSV files.
package repository

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"flinter-test/internal/domain"
	"flinter-test/internal/usecase"
)

const (
	readBufferSize = 1 << 20
	scanChunkSize  = 64 << 10
	// ctxCheckInterval bounds how many rows are parsed between cancellation checks.
	ctxCheckInterval = 1 << 16
)

// ErrEmptyInput is returned when the input file has no header line.
var ErrEmptyInput = errors.New("input file is empty")

// AdRecordCSVRepository is a usecase.AdRecordRepository that reads ad records
// from CSV files, splitting each file into newline-aligned byte ranges so the
// partitions can be parsed concurrently.
type AdRecordCSVRepository struct{}

// NewAdRecordCSVRepository creates an AdRecordCSVRepository.
func NewAdRecordCSVRepository() *AdRecordCSVRepository {
	return &AdRecordCSVRepository{}
}

// Partitions validates the header of the CSV file at path and splits its data
// rows into at most n newline-aligned byte ranges.
func (r *AdRecordCSVRepository) Partitions(path string, n int) ([]usecase.RecordStream, error) {
	if n < 1 {
		return nil, fmt.Errorf("partition count must be at least 1, got %d", n)
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, fmt.Errorf("%s is a directory", path)
	}
	size := info.Size()

	header, dataStart, err := readHeader(f)
	if err != nil {
		return nil, err
	}
	layout, err := parseHeader(header)
	if err != nil {
		return nil, err
	}

	bounds, err := splitRanges(f, dataStart, size, n)
	if err != nil {
		return nil, err
	}

	streams := make([]usecase.RecordStream, 0, len(bounds)-1)
	for i := 0; i+1 < len(bounds); i++ {
		if bounds[i] < bounds[i+1] {
			streams = append(streams, &stream{path: path, start: bounds[i], end: bounds[i+1], layout: layout})
		}
	}
	return streams, nil
}

// readHeader returns the first line of the file and the offset right after it.
func readHeader(f *os.File) ([]byte, int64, error) {
	r := bufio.NewReaderSize(f, scanChunkSize)
	line, err := r.ReadSlice('\n')
	switch {
	case errors.Is(err, bufio.ErrBufferFull):
		return nil, 0, errors.New("header line is too long")
	case err != nil && !errors.Is(err, io.EOF):
		return nil, 0, err
	}
	dataStart := int64(len(line))
	line = bytes.TrimRight(line, "\r\n")
	if len(bytes.TrimSpace(line)) == 0 {
		return nil, 0, ErrEmptyInput
	}
	return line, dataStart, nil
}

// splitRanges returns n+1 offsets delimiting n contiguous byte ranges of
// [start, end) where every inner boundary sits at the beginning of a line.
func splitRanges(r io.ReaderAt, start, end int64, n int) ([]int64, error) {
	bounds := make([]int64, 0, n+1)
	bounds = append(bounds, start)
	chunk := (end - start) / int64(n)
	for i := 1; i < n; i++ {
		target := start + int64(i)*chunk
		prev := bounds[len(bounds)-1]
		if target < prev {
			target = prev
		}
		aligned, err := nextLineStart(r, target, end)
		if err != nil {
			return nil, err
		}
		bounds = append(bounds, aligned)
	}
	return append(bounds, end), nil
}

// nextLineStart returns the smallest line start >= offset, or end if none.
// Scanning begins at offset-1 so an offset already at a line start is kept.
func nextLineStart(r io.ReaderAt, offset, end int64) (int64, error) {
	if offset <= 0 {
		return 0, nil
	}
	buf := make([]byte, scanChunkSize)
	for pos := offset - 1; pos < end; {
		n, err := r.ReadAt(buf, pos)
		if i := bytes.IndexByte(buf[:n], '\n'); i >= 0 {
			return pos + int64(i) + 1, nil
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return end, nil
			}
			return 0, err
		}
		pos += int64(n)
	}
	return end, nil
}

type stream struct {
	path       string
	start, end int64
	layout     columnLayout
}

// Stream parses every line of the partition, emitting valid records.
func (s *stream) Stream(ctx context.Context, emit func(domain.AdRecord)) (usecase.StreamStats, error) {
	var stats usecase.StreamStats

	f, err := os.Open(s.path)
	if err != nil {
		return stats, err
	}
	defer f.Close()

	reader := bufio.NewReaderSize(io.NewSectionReader(f, s.start, s.end-s.start), readBufferSize)
	parser := newLineParser(s.layout)

	for {
		line, err := reader.ReadSlice('\n')
		if errors.Is(err, bufio.ErrBufferFull) {
			stats.Rows++
			stats.Malformed++
			err = discardLine(reader)
			if errors.Is(err, io.EOF) {
				return stats, ctx.Err()
			}
			if err != nil {
				return stats, err
			}
			continue
		}

		if trimmed := bytes.TrimRight(line, "\r\n"); len(trimmed) > 0 {
			stats.Rows++
			if record, ok := parser.parse(trimmed); ok {
				emit(record)
			} else {
				stats.Malformed++
			}
			if stats.Rows%ctxCheckInterval == 0 {
				if ctxErr := ctx.Err(); ctxErr != nil {
					return stats, ctxErr
				}
			}
		}

		if err != nil {
			if errors.Is(err, io.EOF) {
				return stats, ctx.Err()
			}
			return stats, err
		}
	}
}

// discardLine skips the remainder of a line that did not fit in the buffer.
func discardLine(r *bufio.Reader) error {
	for {
		_, err := r.ReadSlice('\n')
		if !errors.Is(err, bufio.ErrBufferFull) {
			return err
		}
	}
}
