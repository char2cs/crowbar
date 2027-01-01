package relocation_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/relocation"
)

var errUnread = errors.New("disk")

type moves struct {
	asked  []string
	labels []string
}

func (m *moves) Request(
	_ context.Context,
	threadID string,
	move runner.Move,
) (
	bool,
	error,
) {
	m.asked = append(m.asked, "request "+threadID)
	m.labels = append(m.labels, move.Label)
	return true, nil
}

func (m *moves) Cancel(
	_ context.Context,
	threadID string,
	_ ledgermove.Withdrawal,
) (
	string,
	error,
) {
	m.asked = append(m.asked, "cancel "+threadID)
	return "req-1", nil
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

type places map[string]string

func (p places) PlaceName(
	_ context.Context,
	_ thread.ID,
	folderID string,
) (
	string,
	error,
) {
	if folderID == "broken" {
		return "", errUnread
	}
	return p[folderID], nil
}

func newRelocator(
	recorded *moves,
) relocation.Relocator {
	return relocation.New(relocation.Deps{Names: places{"f1": "Plans", "": "Work"}, Request: recorded, Cancel: recorded, Thread: recorded})
}

func TestNew_MoveAsksTheMoveRequest(t *testing.T) {
	recorded := &moves{}

	ready, err := newRelocator(recorded).Move(t.Context(), "t1", runner.Move{})

	require.NoError(t, err)
	assert.True(t, ready)
	assert.Equal(t, []string{"request t1"}, recorded.asked)
}
