package relay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/injection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
)

type retirements []string

func (r *retirements) Retire(
	runnerID string,
) {
	*r = append(*r, runnerID)
}

func TestInjectionRecords_ForgetRetiresTheRunnersCredentials(t *testing.T) {
	var retired retirements
	records := relay.NewInjectionRecords(injection.NewRegistry(), &retired)

	records.Forget("r1")

	assert.Equal(t, retirements{"r1"}, retired)
}

func TestInjectionRecords_ForgetDropsWhatRecordWasGiven(t *testing.T) {
	registry := injection.NewRegistry()
	records := relay.NewInjectionRecords(registry, &retirements{})
	records.Record("r1", "doc")

	_, recorded := registry.ConsumeInjectedPrefix("r1", "doc\n\nhello")
	records.Record("r1", "doc")
	records.Forget("r1")
	_, forgotten := registry.ConsumeInjectedPrefix("r1", "doc\n\nhello")

	assert.True(t, recorded)
	assert.False(t, forgotten)
}
