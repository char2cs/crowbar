//go:build darwin && !cgo

package clockset_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/alarm/internal/clockset"
)

func TestWatch_NeedsCgo(t *testing.T) {
	_, _, err := clockset.Watch()

	require.ErrorContains(t, err, "cgo")
}
