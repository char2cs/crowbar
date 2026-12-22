package substrate_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPromptTraits_ReadTheProvidersPromptPresentation(t *testing.T) {
	_, hooks := claudeHooks(t)

	chars, _ := hooks.Prompts.PromptLeadingSigils()

	assert.True(t, hooks.Prompts.PromptIsCommand("/compact"))
	assert.False(t, hooks.Prompts.PromptIsCommand("hello"))
	assert.NotEmpty(t, chars)
	assert.False(t, hooks.Prompts.MatchInjectedPrompt("hello"))
}
