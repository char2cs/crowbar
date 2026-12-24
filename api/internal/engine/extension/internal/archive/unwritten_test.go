package archive_test

import (
	"errors"
	"fmt"
	"io/fs"
	"strconv"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/archive"
)

type storeCode int

func (c storeCode) Error() string { return "store result " + strconv.Itoa(int(c)) }

func (c storeCode) Code() int { return int(c) }

func TestUnwritten(t *testing.T) {
	tests := []struct {
		name  string
		cause error
		want  bool
		kind  problem.Code
	}{
		{name: "no space", cause: &fs.PathError{Op: "write", Path: "a", Err: syscall.ENOSPC}, want: true, kind: problem.Unavailable},
		{name: "over quota", cause: syscall.EDQUOT, want: true, kind: problem.Unavailable},
		{name: "read-only volume", cause: syscall.EROFS, want: true, kind: problem.Unavailable},
		{name: "failing disk", cause: syscall.EIO, want: true, kind: problem.Unavailable},
		{name: "no permission", cause: syscall.EACCES, want: true, kind: problem.Forbidden},
		{name: "operation not permitted", cause: syscall.EPERM, want: true, kind: problem.Forbidden},
		{name: "full store", cause: storeCode(13), want: true, kind: problem.Unavailable},
		{name: "extended store I/O failure", cause: storeCode(778), want: true, kind: problem.Unavailable},
		{name: "store constraint", cause: storeCode(19), kind: problem.Internal},
		{name: "a missing file", cause: syscall.ENOENT, kind: problem.NotFound},
		{name: "a bad component", cause: errors.New("invalid magic number"), kind: problem.Internal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cause := fmt.Errorf("unpack: %w", tt.cause)

			got := archive.Unwritten(cause)

			require.ErrorIs(t, got, tt.cause)
			assert.Equal(t, tt.want, archive.WriteFailed(cause))
			assert.Equal(t, tt.want, errors.Is(got, archive.ErrUnwritten))
			assert.Equal(t, tt.kind, problem.CodeOf(got))
		})
	}
}
