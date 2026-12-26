package relocation_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/relocation"
)

type moves struct {
	asked []string
}

func (m *moves) Request(
	_ context.Context,
	threadID string,
	_ runner.Move,
) (
	bool,
	error,
) {
	m.asked = append(m.asked, "request "+threadID)
	return true, nil
}

func (m *moves) Cancel(
	_ context.Context,
	threadID string,
	_ string,
) error {
	m.asked = append(m.asked, "cancel "+threadID)
	return nil
}

func (m *moves) ApplyMove(
	_ context.Context,
	threadID string,
	_ string,
	_ string,
) error {
	m.asked = append(m.asked, "apply "+threadID)
	return nil
}

func (m *moves) FailMove(
	_ context.Context,
	threadID string,
	_ string,
	_ string,
) error {
	m.asked = append(m.asked, "fail "+threadID)
	return nil
}

func newRelocator(
	recorded *moves,
) relocation.Relocator {
	return relocation.New(relocation.Deps{Request: recorded, Cancel: recorded, Thread: recorded})
}

func TestNew_MoveAsksTheMoveRequest(t *testing.T) {
	recorded := &moves{}

	ready, err := newRelocator(recorded).Move(t.Context(), "t1", runner.Move{})

	require.NoError(t, err)
	assert.True(t, ready)
	assert.Equal(t, []string{"request t1"}, recorded.asked)
}
