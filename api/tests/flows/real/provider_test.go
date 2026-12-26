package real_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/tests/flows/real"
)

func TestProviders(t *testing.T) {
	var names []string
	for _, provider := range real.Providers() {
		names = append(names, provider.Name)
		assert.NotEmpty(t, provider.Files, provider.Name)
	}
	assert.Equal(t, []string{"claude", "codex", "hermes"}, names)
}
