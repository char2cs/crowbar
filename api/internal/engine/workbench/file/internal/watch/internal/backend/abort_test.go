package backend_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/backend"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

var (
	errReason = errors.New("reason")
	errClose  = errors.New("close failed")
)

type closingBackend struct {
	closeErr error
	closed   int
}

func (c *closingBackend) Events() <-chan stream.Event { return nil }

func (c *closingBackend) Errors() <-chan error { return nil }

func (c *closingBackend) Close() error {
	c.closed++
	return c.closeErr
}

func TestAbort(t *testing.T) {
	tests := []struct {
		name     string
		closeErr error
		wantBoth bool
	}{
		{name: "returns the reason", closeErr: nil},
		{name: "joins the close failure", closeErr: errClose, wantBoth: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			be := &closingBackend{closeErr: tt.closeErr}

			err := backend.Abort(errReason, be)

			require.ErrorIs(t, err, errReason)
			assert.Equal(t, tt.wantBoth, errors.Is(err, errClose))
			assert.Equal(t, 1, be.closed)
		})
	}
}
