package read_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/read"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/dialogue"
)

func TestAdopted_HoldsEveryRunnerOfTheChat(t *testing.T) {
	got := read.Adopted(chat.Chat{Runners: []dialogue.Runner{{ID: "a"}, {ID: "b"}}})

	assert.Equal(t, read.RunnerSet{"a": {}, "b": {}}, got)
	assert.Empty(t, read.Adopted(chat.Chat{}))
}
