package provider_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/provider"
)

func TestErrors_SlashFailuresAreDistinct(t *testing.T) {
	assert.NotErrorIs(t, provider.ErrSlashTimeout, provider.ErrSlashSuperseded)
}
