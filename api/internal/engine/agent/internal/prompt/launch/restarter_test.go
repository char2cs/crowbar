package launch_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/launch"
)

type restartPlans struct {
	required bool
	launched selection.Selection
	desired  selection.Selection
}

func (p *restartPlans) RestartRequired(
	_ *descriptor.Descriptor,
	launched selection.Selection,
	desired selection.Selection,
) bool {
	p.launched, p.desired = launched, desired
	return p.required
}

func descriptorWith(
	strategy string,
) (
	d *descriptor.Descriptor,
) {
	d = &descriptor.Descriptor{}
	d.Presentation.PromptSubmit = &descriptor.PromptSubmitSpec{Strategy: strategy}
	return d
}

type records map[string]record.Record

func (r records) Get(
	_ context.Context,
	id string,
) (
	record.Record,
	error,
) {
	row, ok := r[id]
	if !ok {
		return record.Record{}, record.ErrNotFound
	}
	return row, nil
}

func newRestarter(
	plans *restartPlans,
) *launch.Restarter {
	return launch.New(records{
		threadID: {ID: threadID, Model: "opus", Effort: "high", PermissionLevel: "ask"},
	}, plans.RestartRequired)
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
		{"nothing to restart for", descriptorWith("type"), false, submission.ErrUnsupported},
		{"no prompt submit declared", &descriptor.Descriptor{}, false, submission.ErrUnsupported},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := newRestarter(&restartPlans{required: tc.required}).Require(t.Context(), threadID, model.Runner{}, tc.d)

			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestRestarterSelectionComparesTheLaunchedWithTheRecordedChoice(t *testing.T) {
	plans := &restartPlans{required: true}
	live := model.Runner{LaunchModel: "sonnet", LaunchEffort: "low", LaunchPermissionLevel: "auto"}

	changed, err := newRestarter(plans).Selection(t.Context(), threadID, live, descriptorWith("type"))

	require.NoError(t, err)
	assert.True(t, changed)
	assert.Equal(t, selection.Selection{Model: "sonnet", Effort: "low", PermissionLevel: "auto"}, plans.launched)
	assert.Equal(t, selection.Selection{Model: "opus", Effort: "high", PermissionLevel: "ask"}, plans.desired)
}

func TestRestarterSelectionOfAnUnknownThreadFails(t *testing.T) {
	_, err := newRestarter(&restartPlans{}).Selection(t.Context(), "nope", model.Runner{}, descriptorWith("type"))

	assert.Error(t, err)
}
