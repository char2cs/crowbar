//go:build !linux && !darwin

package cpu

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewThreadUnsupported(t *testing.T) {
	cpu, err := New()
	require.ErrorIs(t, err, ErrThreadUnusable)
	require.Nil(t, cpu)
}
