package chat_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/store/ledger/internal/chat"
)

func fired(
	ch <-chan struct{},
) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

func TestWriter_EachWakeClosesTheArmedSignalOnce(
	t *testing.T,
) {
	w, release := chat.NewTable(1).Acquire("c1")
	defer release()
	w.Wake()

	first := w.Changed()
	assert.Equal(t, first, w.Changed(), "one signal until the next wake")
	assert.False(t, fired(first))
	w.Wake()
	assert.True(t, fired(first))
	assert.False(t, fired(w.Changed()))
}
