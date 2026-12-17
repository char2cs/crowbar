//go:build !linux && !(darwin && cgo)

package wacogo

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewThreadCPUUnsupported(t *testing.T) {
	cpu, err := NewThreadCPU()
	require.ErrorIs(t, err, ErrThreadCPUUnusable)
	require.Nil(t, cpu)
}
