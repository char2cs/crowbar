package live_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
)

type oneThread struct {
	supplier.Records
}

func (oneThread) Get(
	_ context.Context,
	id string,
) (
	record.Record,
	error,
) {
	if id != "t1" {
		return record.Record{}, problem.ErrNotFound
	}
	return record.Record{ID: id, ProviderID: "claude"}, nil
}

func capabilities(
	t *testing.T,
) live.CapabilityStages {
	t.Helper()
	return live.NewCapabilityStages(oneThread{}, lookup.NewDescriptors(descriptor.New(t.TempDir())))
}

func TestCapabilityStages_ContextResolvesTheThreadsRecordAndProviderDescriptor(t *testing.T) {
	view, err := capabilities(t).Context.Of(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, "t1", view.Record.ID)
	assert.Equal(t, "claude", view.Descriptor.ID)
}

func TestCapabilityStages_ContextRefusesAThreadThatDoesNotExist(t *testing.T) {
	_, err := capabilities(t).Context.Of(t.Context(), "gone")

	require.Error(t, err)
}
