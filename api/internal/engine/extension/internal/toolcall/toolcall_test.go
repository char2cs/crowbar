package toolcall_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew_ADoneOutcomeIsTheResult(t *testing.T) {
	caller := newWorld(t).caller()

	got, err := caller.Call(t.Context(), "", "claude", asking(done("ok"), nil))

	require.NoError(t, err)
	assert.Equal(t, "ok", got.Text)
}
