package finish_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/finish"
	lapsepkg "github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/spy"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const succeedID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d420"

func TestSucceed(t *testing.T) {
	t.Parallel()

	tests := []succeedCase{
		{name: "the outcome text is kept as an item", text: "Worktree ready", wantState: domainoperation.Succeeded, wantLabels: []string{"A", "B", "Worktree ready"}},
		{name: "empty text adds no item", wantState: domainoperation.Succeeded, wantLabels: []string{"A", "B"}},
		{name: "a lapsed operation is stale", text: "late", lapse: true, wantState: domainoperation.Lapsed, wantCode: problem.InvalidArgument},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type succeedCase struct {
	name       string
	text       string
	lapse      bool
	wantState  domainoperation.State
	wantLabels []string
	wantCode   problem.Code
}

func (c succeedCase) check(t *testing.T) {
	t.Parallel()

	ops, _ := spy.NewOps(t)
	clock := spy.NewClock()
	spy.MustStart(t, ops, clock, spy.TestSpec(succeedID))
	if c.lapse {
		_, err := lapsepkg.Lapse(context.Background(), ops, clock, succeedID, "Crowbar restarted")
		require.NoError(t, err)
	}

	_, err := finish.Succeed(context.Background(), ops, clock, succeedID, c.text)

	held := spy.MustFind(t, ops, succeedID)
	assert.Equal(t, c.wantCode, spy.CodeOf(err))
	assert.Equal(t, c.wantState, held.State)
	if c.wantLabels != nil {
		assert.Equal(t, c.wantLabels, labelsOf(held.Items))
	}
}

func labelsOf(
	items []domainoperation.Item,
) (
	labels []string,
) {
	for _, item := range items {
		labels = append(labels, item.Label)
	}
	return labels
}
