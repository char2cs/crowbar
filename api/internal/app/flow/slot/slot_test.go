package slot_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
)

func TestNew(t *testing.T) {
	flow := slot.New(nil, nil, nil, nil, nil, nil)

	_, err := flow.Pull(t.Context(), slot.Query{Mode: "fork"})

	require.ErrorIs(t, err, slot.ErrUnknownMode)
}
