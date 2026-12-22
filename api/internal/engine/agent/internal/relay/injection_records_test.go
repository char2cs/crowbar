package relay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/injection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
)

func TestInjectionRecords_ForgetDropsWhatRecordWasGiven(t *testing.T) {
	registry := injection.NewRegistry()
	records := relay.NewInjectionRecords(registry)
	records.Record("r1", "doc")

	_, recorded := registry.ConsumeInjectedPrefix("r1", "doc\n\nhello")
	records.Record("r1", "doc")
	records.Forget("r1")
	_, forgotten := registry.ConsumeInjectedPrefix("r1", "doc\n\nhello")

	assert.True(t, recorded)
	assert.False(t, forgotten)
}
