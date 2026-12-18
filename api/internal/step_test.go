package internal

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type plainCase struct {
	err error
}

func (c plainCase) check(
	t *testing.T,
) {
	var sawLayers layers
	open := plain(func(
		_ env,
		in layers,
	) (
		layers,
		closer,
		error,
	) {
		sawLayers = in
		return in, nil, c.err
	})

	out, shut, err := open(context.Background(), env{}, layers{})

	require.ErrorIs(t, err, c.err)
	assert.Equal(t, sawLayers, out)
	assert.Nil(t, shut)
}

func TestPlain(t *testing.T) {
	tests := map[string]plainCase{
		"opens":      {err: nil},
		"open fails": {err: errors.New("open failed")},
	}
	for name, tc := range tests {
		t.Run(name, tc.check)
	}
}
