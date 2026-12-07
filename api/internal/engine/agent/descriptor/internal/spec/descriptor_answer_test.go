package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDescriptor_AnswerFor(t *testing.T) {
	descriptor := decodeDescriptor(t, sampleDescriptor)

	answer, ok := descriptor.AnswerFor("permission")
	assert.True(t, ok)
	assert.Equal(t, 270, answer.TimeoutSeconds)
	assert.Equal(t, "answers", answer.AnswersInto)
	assert.Equal(t, map[string]string{"allow": "{}"}, answer.Responses)

	refused := []struct {
		name  string
		event string
	}{
		{"observed only", "observed_only"},
		{"inbound event", "session_start"},
		{"undeclared event", "absent"},
		{"outbound event", "compact_start"},
	}
	for _, testCase := range refused {
		t.Run(testCase.name, func(t *testing.T) {
			_, ok := descriptor.AnswerFor(testCase.event)
			assert.False(t, ok)
		})
	}
}

func TestDescriptor_AnswerForRefusesAnAskWithoutReplies(t *testing.T) {
	descriptor := decodeDescriptor(t, "events:\n  permission:\n    ask: PermissionRequest\n")

	_, ok := descriptor.AnswerFor("permission")

	assert.False(t, ok)
}
