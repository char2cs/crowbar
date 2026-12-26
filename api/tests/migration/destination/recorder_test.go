package destination

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecorder_PutCountsDurableWritesByKey(t *testing.T) {
	r := NewRecorder()

	require.NoError(t, r.Put(context.Background(), "a", []byte("1")))
	require.NoError(t, r.Put(context.Background(), "a", []byte("2")))
	require.NoError(t, r.DropLegacy(context.Background()))

	assert.Equal(t, 2, r.Puts[HandoffPrefix+"a"])
	assert.Equal(t, []byte("2"), r.Values["a"])
	assert.Equal(t, 3, r.Seen)
	assert.ElementsMatch(t, []string{HandoffPrefix + "a"}, r.Keys(HandoffPrefix))
	require.NoError(t, r.Close())
}

func TestRecorder_KillAtFailsTheChosenWriteWithoutRecordingIt(t *testing.T) {
	r := NewRecorder()
	r.KillAt = 2

	require.NoError(t, r.Put(context.Background(), "first", nil))
	require.ErrorIs(t, r.Put(context.Background(), "second", nil), ErrKilled)

	assert.Empty(t, r.Keys(HandoffPrefix+"second"))
	assert.Equal(t, 1, r.Puts[HandoffPrefix+"first"])
}
