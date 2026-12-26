package notice

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type FakeRecords struct {
	mu      sync.Mutex
	Records map[string]modelrecord.Record
	Applied []asynxModels.Command[modelrecord.Record]
	Err     error
}

func (r *FakeRecords) Get(
	_ context.Context,
	id string,
) (
	modelrecord.Record,
	error,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	record, ok := r.Records[id]
	if !ok {
		return modelrecord.Record{}, errors.New("no such thread")
	}
	return record, nil
}

func (r *FakeRecords) Apply(
	_ context.Context,
	command asynxModels.Command[modelrecord.Record],
) (
	modelrecord.Record,
	error,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Applied = append(r.Applied, command)
	return modelrecord.Record{}, r.Err
}

type DueRecorder struct {
	mu       sync.Mutex
	Spaces   []string
	Payloads []Payload
	Err      error
}

func (r *DueRecorder) MoveDue(
	_ context.Context,
	spaceID string,
	payload Payload,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Spaces = append(r.Spaces, spaceID)
	r.Payloads = append(r.Payloads, payload)
	return r.Err
}

func RequireFailure(
	t *testing.T,
	err error,
	text string,
) {
	t.Helper()
	if text == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorContains(t, err, text)
}
