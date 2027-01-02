package reviver_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/reviver"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type revival struct {
	leadErr  error
	disabled error
	busy     error
	resolved []string
	launched []submission.Request[*mapping.AliasDescriptor]
	chosen   *selection.Chat
}

func (r *revival) reviver() reviver.Reviver {
	return reviver.New(reviver.Deps{
		RequireEnabled: func(
			context.Context,
			string,
		) error {
			return r.disabled
		},
		RequireNotBusy: func(
			context.Context,
			string,
		) error {
			return r.busy
		},
		Target: func(
			context.Context,
			string,
			string,
		) (
			submission.Target[*mapping.AliasDescriptor],
			error,
		) {
			return submission.Target[*mapping.AliasDescriptor]{Descriptor: &mapping.AliasDescriptor{ID: "codex"}}, nil
		},
		ByThread: func(string) (
			model.Runner,
			bool,
		) {
			return model.Runner{ID: "r1"}, true
		},
		Lead: func(
			_ context.Context,
			sending submission.Request[*mapping.AliasDescriptor],
		) (
			string,
			error,
		) {
			return "about " + sending.Text, r.leadErr
		},
		Launch: func(
			_ context.Context,
			_ lease.Hold,
			sending submission.Request[*mapping.AliasDescriptor],
			planned delivery.Plan[*mapping.AliasDescriptor],
		) (
			submission.Submission,
			error,
		) {
			r.launched = append(r.launched, sending)
			r.chosen = planned.Selection
			return submission.Submission{RunnerID: "r2"}, nil
		},
		Resolve: func(
			_ context.Context,
			_ string,
			provider string,
			live model.Runner,
			d *mapping.AliasDescriptor,
		) (
			delivery.Plan[*mapping.AliasDescriptor],
			error,
		) {
			r.resolved = append(r.resolved, provider+"/"+live.ID+"/"+d.ID)
			return delivery.Plan[*mapping.AliasDescriptor]{Provider: provider}, nil
		},
	})
}

func TestReviverPlan_OfADisabledProviderFails(t *testing.T) {
	disabled := errors.New("provider disabled")
	r := &revival{disabled: disabled}

	_, err := r.reviver().Plan(t.Context(), "t1", "codex")

	require.ErrorIs(t, err, disabled)
	assert.Empty(t, r.resolved)
}

func TestReviverPlan_OfABusyThreadFails(t *testing.T) {
	r := &revival{busy: submission.ErrBusy}

	_, err := r.reviver().Plan(t.Context(), "t1", "codex")

	require.ErrorIs(t, err, submission.ErrBusy)
}

func TestReviverPlan_ResolvesTheDeliveryAgainstTheLiveRunner(t *testing.T) {
	r := &revival{}

	got, err := r.reviver().Plan(t.Context(), "t1", "codex")

	require.NoError(t, err)
	assert.Equal(t, "codex", got.Provider)
	assert.Equal(t, []string{"codex/r1/codex"}, r.resolved)
}

func TestReviverLaunch_CarriesTheSelectionAndTheRequestToTheCarrier(t *testing.T) {
	r := &revival{}
	chosen := &selection.Chat{Model: "m1"}

	got, err := r.reviver().Launch(t.Context(), nil, record.Record{ID: "t1"}, "req-1", "hello", chosen, delivery.Plan[*mapping.AliasDescriptor]{})

	require.NoError(t, err)
	assert.Equal(t, "r2", got.RunnerID)
	assert.Same(t, chosen, r.chosen)
	require.Len(t, r.launched, 1)
	assert.Equal(t, "req-1", r.launched[0].ID)
	assert.Equal(t, "hello", r.launched[0].Text)
	assert.Equal(t, "about hello", r.launched[0].Lead)
}

func TestReviverLaunch_AMentionThatCannotBeToldLaunchesNothing(t *testing.T) {
	r := &revival{leadErr: submission.ErrMentionGone}

	_, err := r.reviver().Launch(t.Context(), nil, record.Record{ID: "t1"}, "req-1", "hello", nil, delivery.Plan[*mapping.AliasDescriptor]{})

	require.ErrorIs(t, err, submission.ErrMentionGone)
	assert.Empty(t, r.launched)
}
