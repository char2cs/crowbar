package submission_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	domainprompt "github.com/char2cs/crowbar/api/internal/domain/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

func TestMentions_CountOnlyInAPersonsMessage(t *testing.T) {
	const text = "see [Ledger](chats/t2)"
	person := domainprompt.WithPerson(t.Context())

	assert.True(t, submission.FromPerson(person))
	assert.Equal(t, []string{"t2"}, submission.Mentions(person, text))
	assert.False(t, submission.FromPerson(t.Context()))
	assert.Empty(t, submission.Mentions(t.Context(), text))
}
