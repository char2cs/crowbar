package relay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/injection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
)

type retirements struct {
	mcpinject.Injector

	retired []string
}

func (r *retirements) Retire(
	runnerID string,
) {
	r.retired = append(r.retired, runnerID)
}

func TestInjectionRecords_ForgetRetiresTheRunnersCredentials(t *testing.T) {
	retired := &retirements{}
	records := relay.NewInjectionRecords(injection.NewRegistry(), mcpinject.Injector{Applier: retired})

	records.Forget("r1")

	assert.Equal(t, []string{"r1"}, retired.retired)
}

func TestInjectionRecords_ForgetDropsWhatRecordWasGiven(t *testing.T) {
	registry := injection.NewRegistry()
	records := relay.NewInjectionRecords(registry, mcpinject.Injector{Applier: &retirements{}})
	records.Record("r1", "doc")

	_, recorded := registry.ConsumeInjectedPrefix("r1", "doc\n\nhello")
	records.Record("r1", "doc")
	records.Forget("r1")
	_, forgotten := registry.ConsumeInjectedPrefix("r1", "doc\n\nhello")

	assert.True(t, recorded)
	assert.False(t, forgotten)
}
