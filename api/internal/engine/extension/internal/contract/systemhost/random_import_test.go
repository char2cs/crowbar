package systemhost_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/systemhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

type failingReader struct{ err error }

func (f failingReader) Read(
	_ []byte,
) (
	int,
	error,
) {
	return 0, f.err
}

func TestRandomImportGetRandomBytes(t *testing.T) {
	boom := errors.New("entropy gone")
	tests := []struct {
		name    string
		source  func() io.Reader
		length  uint64
		want    []byte
		wantErr error
	}{
		{name: "the requested length", source: func() io.Reader { return bytes.NewReader([]byte{1, 2, 3, 4}) }, length: 3, want: []byte{1, 2, 3}},
		{name: "zero bytes", source: func() io.Reader { return bytes.NewReader(nil) }, length: 0, want: []byte{}},
		{name: "a source that runs dry", source: func() io.Reader { return bytes.NewReader([]byte{1}) }, length: 2, wantErr: io.ErrUnexpectedEOF},
		{name: "a failing source", source: func() io.Reader { return failingReader{err: boom} }, length: 1, wantErr: boom},
		{name: "too large a request", source: func() io.Reader { return bytes.NewReader(nil) }, length: 1<<20 + 1, wantErr: fault.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := systemhost.NewRandomImport(tt.source()).GetRandomBytes(context.Background(), tt.length)

			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestRandomImportGetRandomU64(t *testing.T) {
	tests := []struct {
		name    string
		source  io.Reader
		want    uint64
		wantErr bool
	}{
		{name: "little endian word", source: bytes.NewReader([]byte{1, 0, 0, 0, 0, 0, 0, 0x80}), want: 0x8000000000000001},
		{name: "a short source", source: bytes.NewReader([]byte{1}), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := systemhost.NewRandomImport(tt.source).GetRandomU64(context.Background())

			require.Equal(t, tt.wantErr, err != nil)
			require.Equal(t, tt.want, got)
		})
	}
}
