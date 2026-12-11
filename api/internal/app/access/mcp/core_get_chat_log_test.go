package mcp_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetChatLog_AChatWithoutTurns(t *testing.T) {
	r := newCoreRig(nil)

	text, err := r.call("get_chat_log", `{"chatId":"other"}`)

	require.NoError(t, err)
	require.Equal(t, "This chat has no turns yet.", text)
}

func TestGetChatLog_ReadFailure(t *testing.T) {
	r := newCoreRig(nil)
	r.logs.err = errors.New("ledger unreadable")

	_, err := r.call("get_chat_log", `{"chatId":"other"}`)

	require.ErrorContains(t, err, "ledger unreadable")
}
