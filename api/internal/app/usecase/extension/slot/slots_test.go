package slot_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	extensionslot "github.com/char2cs/crowbar/api/internal/app/usecase/extension/slot"
)

type fakePuller struct {
	queries []slot.Query
	answers []slot.Contribution
	err     error
}

func (f *fakePuller) Pull(
	_ context.Context,
	query slot.Query,
) (
	[]slot.Contribution,
	error,
) {
	f.queries = append(f.queries, query)
	return f.answers, f.err
}

func TestSlotsPullsThroughTheFlow(t *testing.T) {
	t.Parallel()
	puller := &fakePuller{answers: []slot.Contribution{{Extension: "git", Status: slot.StatusPending}}}

	views, err := extensionslot.New(puller).Slots(context.Background(), "s1", "f1", "new-thread.footer", "new")

	require.NoError(t, err)
	assert.Equal(t, []slot.Query{{Space: "s1", Folder: "f1", Mode: "new"}}, puller.queries)
	require.Len(t, views, 1)
	assert.Equal(t, "git", views[0].Extension)
	assert.Equal(t, "pending", views[0].Status)
	assert.Nil(t, views[0].Footer)
}
