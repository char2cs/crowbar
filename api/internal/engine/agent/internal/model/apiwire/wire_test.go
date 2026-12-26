package apiwire_test

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiwire"

	"github.com/stretchr/testify/assert"
)

type closer struct{ closed bool }

func (c *closer) Close() error {
	c.closed = true
	return nil
}

func TestNewWire_ComposesItsPartsAndClosesTheCloser(t *testing.T) {
	closing := &closer{}
	var shut io.Closer = closing

	wire := apiwire.NewWire(nil, nil, nil, shut)

	require.NoError(t, wire.Close())
	assert.True(t, closing.closed)
}
