package foldercorpus_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/tests/migration/foldercorpus"
)

func TestRecordedChats_HandsBackItsRecords(t *testing.T) {
	recorded := foldercorpus.RecordedChats{Records: []legacy.ChatRecord{{ID: "c"}}}

	got, err := recorded.Chats(t.Context(), home.Home{})

	require.NoError(t, err)
	assert.Equal(t, recorded.Records, got)
}
