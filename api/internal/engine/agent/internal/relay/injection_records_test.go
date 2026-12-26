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
	revoked []string
	unbound []string
}

func (r *retirements) Unbind(
	relayID string,
) {
	r.unbound = append(r.unbound, relayID)
}

func (r *retirements) Retire(
	runnerID string,
) []string {
	r.retired = append(r.retired, runnerID)
	return r.revoked
}

func TestInjectionRecords_ForgetRetiresTheRunnersCredentials(t *testing.T) {
	retired := &retirements{}
	records := relay.NewInjectionRecords(injection.NewRegistry(), mcpinject.Injector{Applier: retired}, owners{})

	records.Forget("r1")

	assert.Equal(t, []string{"r1"}, retired.retired)
}

func TestInjectionRecords_ForgetDropsWhatRecordWasGiven(t *testing.T) {
	registry := injection.NewRegistry()
	records := relay.NewInjectionRecords(registry, mcpinject.Injector{Applier: &retirements{}}, owners{})
	records.Record("r1", "doc")

	_, recorded := registry.ConsumeInjectedPrefix("r1", "doc\n\nhello")
	records.Record("r1", "doc")
	records.Forget("r1")
	_, forgotten := registry.ConsumeInjectedPrefix("r1", "doc\n\nhello")

	assert.True(t, recorded)
	assert.False(t, forgotten)
}

func TestInjectionRecords_ARevokedRelayNoThreadRecordedIsUnbound(t *testing.T) {
	retired := &retirements{revoked: []string{"never-opened", "recorded"}}
	records := relay.NewInjectionRecords(
		injection.NewRegistry(),
		mcpinject.Injector{Applier: retired},
		owners{recorded: map[string]string{"recorded": "t1"}},
	)

	records.Forget("r1")

	assert.Equal(t, []string{"never-opened"}, retired.unbound)
}
