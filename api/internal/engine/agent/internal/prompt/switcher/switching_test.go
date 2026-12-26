package switcher_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/switcher"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	threadID  = "t1"
	requestID = "11111111-1111-4111-8111-111111111111"
)

type switching struct {
	row         record.Record
	live        bool
	liveProv    string
	validateErr error
	planErr     error
	committed   []*selection.Chat
	planned     []string
	launched    []delivery.Plan[*mapping.AliasDescriptor]
	chosen      *selection.Chat
	entered     int
	left        int
}

func newSwitching(
	provider string,
) *switching {
	return &switching{row: record.Record{ID: threadID, ProviderID: provider}, liveProv: provider}
}

func newLiveSwitching(
	provider string,
) *switching {
	s := newSwitching(provider)
	s.live = true
	return s
}

func (s *switching) switcher() switcher.Switcher {
	return switcher.New(switcher.Deps{
		Holds: lease.NewHolds(exclusion.NewLocks(), exclusion.NewParks()),
		ByThread: func(string) (
			model.Runner,
			bool,
		) {
			return model.Runner{ID: "r1", ProviderID: s.liveProv}, s.live
		},
		Enter: func(
			context.Context,
			string,
			model.Phase,
		) func() {
			s.entered++
			return func() { s.left++ }
		},
		ReplacementPhase: func(string) model.Phase { return model.Phase("") },
		Validate: func(
			_ context.Context,
			_,
			_ string,
			_ *selection.Chat,
		) error {
			return s.validateErr
		},
		Commit: func(
			_ context.Context,
			_ string,
			chosen *selection.Chat,
		) error {
			s.committed = append(s.committed, chosen)
			return nil
		},
		Held: func(
			ctx context.Context,
			held lease.Hold,
			_ string,
			_ string,
			_ string,
			admit submission.Admit,
		) (
			submission.Submission,
			error,
		) {
			got, handled, err := admit(s.row, requestID)
			if handled || err != nil {
				return got, err
			}
			return submission.Submission{RunnerID: "typed"}, nil
		},
		Plan: func(
			_ context.Context,
			_,
			provider string,
		) (
			delivery.Plan[*mapping.AliasDescriptor],
			error,
		) {
			s.planned = append(s.planned, provider)
			return delivery.Plan[*mapping.AliasDescriptor]{Provider: provider}, s.planErr
		},
		Launch: func(
			_ context.Context,
			_ lease.Hold,
			_ record.Record,
			_ string,
			_ string,
			chosen *selection.Chat,
			planned delivery.Plan[*mapping.AliasDescriptor],
		) (
			submission.Submission,
			error,
		) {
			s.chosen = chosen
			s.launched = append(s.launched, planned)
			return submission.Submission{RunnerID: "launched"}, nil
		},
	})
}

func (s *switching) send(
	t *testing.T,
	provider string,
	chosen *selection.Chat,
) (
	submission.Submission,
	error,
) {
	t.Helper()
	return s.switcher().Send(t.Context(), threadID, "hello", requestID, provider, chosen)
}

func TestSwitcherSend_ToAnotherProviderLaunchesThatProvider(t *testing.T) {
	s := newLiveSwitching("claude")
	chosen := &selection.Chat{Model: "m1"}

	got, err := s.send(t, "codex", chosen)

	require.NoError(t, err)
	assert.Equal(t, "launched", got.RunnerID)
	assert.Equal(t, []string{"codex"}, s.planned)
	assert.Same(t, chosen, s.chosen)
	assert.Equal(t, 1, s.entered)
	assert.Equal(t, 1, s.left)
}

func TestSwitcherSend_ToTheLiveProviderCommitsTheStagedSelectionAndGoesOnToTheDelivery(t *testing.T) {
	s := newLiveSwitching("claude")
	chosen := &selection.Chat{Model: "m1"}

	got, err := s.send(t, "claude", chosen)

	require.NoError(t, err)
	assert.Equal(t, "typed", got.RunnerID)
	assert.Equal(t, []*selection.Chat{chosen}, s.committed)
	assert.Empty(t, s.launched)
}

func TestSwitcherSend_RevivesTheLastProviderOfAThreadWithNoLiveRunner(t *testing.T) {
	s := newSwitching("claude")

	got, err := s.send(t, "", nil)

	require.NoError(t, err)
	assert.Equal(t, "launched", got.RunnerID)
	assert.Equal(t, []string{"claude"}, s.planned)
}

func TestSwitcherSend_OfAThreadThatNoLongerRecordsItsProviderFails(t *testing.T) {
	s := newSwitching("")

	_, err := s.send(t, "", nil)

	require.ErrorIs(t, err, submission.ErrProviderUnknown)
	assert.Empty(t, s.launched)
}

func TestSwitcherSend_RefusesASelectionTheProviderDoesNotDeclare(t *testing.T) {
	s := newLiveSwitching("claude")
	s.validateErr = problem.ErrInvalidArgument

	_, err := s.send(t, "", &selection.Chat{Model: "nope"})

	require.ErrorIs(t, err, problem.ErrInvalidArgument)
	assert.Empty(t, s.launched)
}

func TestSwitcherSend_RefusesADisabledProvider(t *testing.T) {
	s := newSwitching("claude")
	s.planErr = errors.New("provider disabled")

	_, err := s.send(t, "", nil)

	require.ErrorIs(t, err, s.planErr)
	assert.Empty(t, s.launched)
}
