package trace

import (
	"bytes"
	"fmt"
	"io"

	"github.com/gin-gonic/gin"
)

const int10Ki = 10 << 10

// truncateRecord10Ki truncates record to 10Ki
func truncateRecord10Ki(record string) string {
	// max length: 10Ki, 10240
	const int10Ki = 10 << 10
	if len(record) > int10Ki {
		return fmt.Sprintf("%s [truncated %d chars]", record[:int10Ki], len(record)-int10Ki)
	}
	return record
}

// recordReadCloser records the bytes read from the io.ReadeCloser
type recordReadCloser struct {
	io.ReadCloser

	record bytes.Buffer
}

func newRecordReadCloser(r io.ReadCloser) *recordReadCloser {
	return &recordReadCloser{ReadCloser: r}
}

// Read overwrites io.ReadCloser.
func (r *recordReadCloser) Read(p []byte) (int, error) {
	return io.TeeReader(r.ReadCloser, &r.record).Read(p)
}

// String returns the recorded bytes as string
func (r *recordReadCloser) String() string { return r.record.String() }

var _ io.Reader = &recordReadCloser{}

// recordResponseWriter records the bytes written to the gin.ResponseWriter
type recordResponseWriter struct {
	gin.ResponseWriter

	record bytes.Buffer
}

func newRecordResponseWriter(w gin.ResponseWriter) *recordResponseWriter {
	return &recordResponseWriter{ResponseWriter: w}
}

// Write overwrites gin.ResponseWriter.
func (w *recordResponseWriter) Write(p []byte) (int, error) {
	return io.MultiWriter(w.ResponseWriter, &w.record).Write(p)
}

// String returns the recorded bytes as string
func (w *recordResponseWriter) String() string { return w.record.String() }

var _ gin.ResponseWriter = &recordResponseWriter{}
