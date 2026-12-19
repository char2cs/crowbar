package restart_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	modelsession "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/restart"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type restartPlans struct {
	required bool
	launched selection.Selection
	desired  selection.Selection
}

func (p *restartPlans) SessionPinsRelay(
	*descriptor.Descriptor,
) bool {
	return false
}

func (p *restartPlans) RestartRequired(
	_ *descriptor.Descriptor,
	launched selection.Selection,
	desired selection.Selection,
) bool {
	p.launched, p.desired = launched, desired
	return p.required
}

const threadID = "t1"

func descriptorWith(
	strategy string,
) *descriptor.Descriptor {
	d := &descriptor.Descriptor{}
	d.Presentation.PromptSubmit = &descriptor.PromptSubmitSpec{Strategy: strategy}
	return d
}

func newRestarter(
	plans *restartPlans,
) *restart.Restarter {
	records := fixture.NewRecords(map[string]threadrecord.Record{
		threadID: {ID: threadID, Model: "opus", Effort: "high", PermissionLevel: "ask"},
	})
	return restart.New(records, plans)
}

func TestRestarterRequire(t *testing.T) {
	tests := []struct {
		name     string
		d        *descriptor.Descriptor
		required bool
		wantErr  error
	}{
		{"a provider that restarts its TUI", descriptorWith(descriptor.DeliveryRestartTUI), false, nil},
		{"a changed selection forces a restart", descriptorWith("type"), true, nil},
		{"nothing to restart for", descriptorWith("type"), false, refusal.ErrUnsupported},
		{"no prompt submit declared", &descriptor.Descriptor{}, false, refusal.ErrUnsupported},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := newRestarter(&restartPlans{required: tc.required}).Require(t.Context(), threadID, modelsession.Runner{}, tc.d)

			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestRestarterSelectionComparesTheLaunchedWithTheRecordedChoice(t *testing.T) {
	plans := &restartPlans{required: true}
	live := modelsession.Runner{LaunchModel: "sonnet", LaunchEffort: "low", LaunchPermissionLevel: "auto"}

	changed, err := newRestarter(plans).Selection(t.Context(), threadID, live, descriptorWith("type"))

	require.NoError(t, err)
	assert.True(t, changed)
	assert.Equal(t, selection.Selection{Model: "sonnet", Effort: "low", PermissionLevel: "auto"}, plans.launched)
	assert.Equal(t, selection.Selection{Model: "opus", Effort: "high", PermissionLevel: "ask"}, plans.desired)
}

func TestRestarterSelectionOfAnUnknownThreadFails(t *testing.T) {
	_, err := newRestarter(&restartPlans{}).Selection(t.Context(), "nope", modelsession.Runner{}, descriptorWith("type"))

	assert.Error(t, err)
}
