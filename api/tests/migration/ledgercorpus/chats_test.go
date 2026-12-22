package ledgercorpus_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration/ledgercorpus"
)

func TestChats_NameThemselves(t *testing.T) {
	assert.Equal(t, "chat-a", ledgercorpus.ChatA().ChatID)
	assert.Equal(t, "chat-b", ledgercorpus.ChatB().ChatID)
	require.NotNil(t, ledgercorpus.Ptr(ledgercorpus.At(1, 2, 3)))
}
