package trace

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func NewUntruncatedAssertFunc(expected string) assert.ValueAssertionFunc {
	return func(t assert.TestingT, actual any, msgAndArgs ...any) bool {
		s, ok := actual.(string)
		if !ok {
			return assert.Fail(t, "value should be a string", msgAndArgs...)
		}

		return assert.Equal(t, expected, s)
	}
}

func NewTruncatedAssertFunc(expected string) assert.ValueAssertionFunc {
	prefix, suffix := expected[:int10Ki], fmt.Sprintf(" [truncated %d chars]", len(expected)-int10Ki)
	return func(t assert.TestingT, actual any, msgAndArgs ...any) bool {
		s, ok := actual.(string)
		if !ok {
			return assert.Fail(t, "value should be a string", msgAndArgs...)
		}

		var fail bool
		fail = assert.Equal(t, prefix, s[:int10Ki], "prefix") || fail
		fail = assert.Equal(t, suffix, s[int10Ki:], "suffix") || fail
		return !fail
	}
}

func Test_truncateRecord10Ki(t *testing.T) {
	tests := []struct {
		name                string
		length              int
		assertFuncGenerator func(string) assert.ValueAssertionFunc
	}{
		{
			name:                "original",
			length:              512,
			assertFuncGenerator: NewUntruncatedAssertFunc,
		},
		{
			name:                "truncated",
			length:              20480,
			assertFuncGenerator: NewTruncatedAssertFunc,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 生成指定长度的字符串
			origin := strings.Repeat("0", tt.length)
			// 生成校验函数
			assertFunc := tt.assertFuncGenerator(origin)
			got := truncateRecord10Ki(origin)
			// 校验结果
			assertFunc(t, got)
		})
	}
}

func Test_recordReadCloser_Read(t *testing.T) {
	type fields struct {
		ReadCloser io.ReadCloser
		record     bytes.Buffer
	}
	type args struct {
		p []byte
	}
	tests := []struct {
		name      string
		fields    fields
		args      args
		want      int
		wantErr   assert.ErrorAssertionFunc
		wantP     []byte
		wantCache *bytes.Buffer
	}{
		{
			name:      "read all",
			fields:    fields{ReadCloser: io.NopCloser(bytes.NewReader([]byte(`Hello`)))},
			args:      args{p: make([]byte, 8)},
			want:      5,
			wantErr:   assert.NoError,
			wantP:     []byte{'H', 'e', 'l', 'l', 'o', 0x00, 0x00, 0x00},
			wantCache: bytes.NewBuffer([]byte(`Hello`)),
		},
		{
			name:      "read part",
			fields:    fields{ReadCloser: io.NopCloser(bytes.NewReader([]byte(`Hello`)))},
			args:      args{p: make([]byte, 3)},
			want:      3,
			wantErr:   assert.NoError,
			wantP:     []byte{'H', 'e', 'l'},
			wantCache: bytes.NewBuffer([]byte(`Hel`)),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &recordReadCloser{
				ReadCloser: tt.fields.ReadCloser,
				record:     tt.fields.record,
			}
			got, err := r.Read(tt.args.p)
			if !tt.wantErr(t, err) {
				return
			}
			assert.Equal(t, tt.want, got, "the number of bytes read")
			assert.Equal(t, tt.wantP, tt.args.p, "p []byte")
			assert.Equal(t, tt.wantCache, &r.record, "record")
		})
	}
}

func Test_recordReadCloser_String(t *testing.T) {
	type fields struct {
		ReadCloser io.ReadCloser
		record     bytes.Buffer
	}
	tests := []struct {
		name   string
		fields fields
		want   string
	}{
		{
			fields: fields{ReadCloser: io.NopCloser(bytes.NewReader([]byte(`Hello, world!`)))},
			want:   "Hello, world!",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &recordReadCloser{
				ReadCloser: tt.fields.ReadCloser,
				record:     tt.fields.record,
			}
			io.ReadAll(r)
			assert.Equal(t, tt.want, r.String())
		})
	}
}

// fakeResponseWriter is only for testing
type fakeResponseWriter struct {
	written int
	err     error
}

// CloseNotify implements gin.ResponseWriter.
func (*fakeResponseWriter) CloseNotify() <-chan bool {
	panic("unimplemented")
}

// Flush implements gin.ResponseWriter.
func (*fakeResponseWriter) Flush() {
	panic("unimplemented")
}

// Header implements gin.ResponseWriter.
func (*fakeResponseWriter) Header() http.Header {
	panic("unimplemented")
}

// Hijack implements gin.ResponseWriter.
func (*fakeResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	panic("unimplemented")
}

// Pusher implements gin.ResponseWriter.
func (*fakeResponseWriter) Pusher() http.Pusher {
	panic("unimplemented")
}

// Size implements gin.ResponseWriter.
func (*fakeResponseWriter) Size() int {
	panic("unimplemented")
}

// Status implements gin.ResponseWriter.
func (*fakeResponseWriter) Status() int {
	panic("unimplemented")
}

// Write implements gin.ResponseWriter.
func (w *fakeResponseWriter) Write(p []byte) (int, error) {
	if w.err != nil {
		return w.written, w.err
	}
	return len(p), nil
}

// WriteHeader implements gin.ResponseWriter.
func (*fakeResponseWriter) WriteHeader(statusCode int) {
	panic("unimplemented")
}

// WriteHeaderNow implements gin.ResponseWriter.
func (*fakeResponseWriter) WriteHeaderNow() {
	panic("unimplemented")
}

// WriteString implements gin.ResponseWriter.
func (*fakeResponseWriter) WriteString(string) (int, error) {
	panic("unimplemented")
}

// Written implements gin.ResponseWriter.
func (*fakeResponseWriter) Written() bool {
	panic("unimplemented")
}

var _ gin.ResponseWriter = &fakeResponseWriter{}

func Test_recordResponseWriter_Write(t *testing.T) {
	type fields struct {
		ResponseWriter gin.ResponseWriter
		record         bytes.Buffer
	}

	type args struct {
		p []byte
	}
	tests := []struct {
		name      string
		fields    fields
		args      args
		want      int
		wantErr   assert.ErrorAssertionFunc
		wantCache *bytes.Buffer
	}{
		{
			name:      "write all",
			fields:    fields{ResponseWriter: &fakeResponseWriter{}},
			args:      args{p: []byte(`hello`)},
			want:      5,
			wantErr:   assert.NoError,
			wantCache: bytes.NewBuffer([]byte(`hello`)),
		},
		{
			name:      "write part",
			fields:    fields{ResponseWriter: &fakeResponseWriter{written: 3, err: errors.New("something wrong")}},
			args:      args{p: []byte(`hello`)},
			want:      3,
			wantErr:   assert.Error,
			wantCache: bytes.NewBuffer(nil),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := &recordResponseWriter{
				ResponseWriter: tt.fields.ResponseWriter,
				record:         tt.fields.record,
			}
			got, err := w.Write(tt.args.p)

			if !tt.wantErr(t, err) {
				return
			}

			if got != tt.want {
				t.Errorf("recordResponseWriter.Write() = %v, want %v", got, tt.want)
			}
			assert.Equal(t, tt.want, got, "the number of bytes written")
			assert.Equal(t, tt.wantCache, &w.record, "record")
		})
	}
}

func Test_recordResponseWriter_String(t *testing.T) {
	type fields struct {
		ResponseWriter gin.ResponseWriter
		record         bytes.Buffer
	}
	tests := []struct {
		name   string
		fields fields
		want   string
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := &recordResponseWriter{
				ResponseWriter: tt.fields.ResponseWriter,
				record:         tt.fields.record,
			}
			if got := w.String(); got != tt.want {
				t.Errorf("recordResponseWriter.String() = %v, want %v", got, tt.want)
			}
		})
	}
}
