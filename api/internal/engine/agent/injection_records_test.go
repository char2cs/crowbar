package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestInjectionRecords_ForgetDropsWhatRecordWasGiven(t *testing.T) {
	w := newWorld(t)
	records := agent.NewInjectionRecords(w.agent)
	stages := agent.StagesOf(w.agent)
	records.Record("r1", "doc")

	_, recorded := stages.Injections.ConsumeInjectedPrefix("r1", "doc\n\nhello")
	records.Record("r1", "doc")
	records.Forget("r1")
	_, forgotten := stages.Injections.ConsumeInjectedPrefix("r1", "doc\n\nhello")

	assert.True(t, recorded)
	assert.False(t, forgotten)
}
