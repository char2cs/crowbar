package capability

import (
	"context"
	"errors"
	"sync"
	"testing"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func NewCapabilities(
	surface string,
	d *spawn.AliasDescriptor,
) CapabilitiesContext {
	return NewCapabilitiesContext(
		CapabilityRecords(surface), FakeCapabilityProvider{Id: "codex"}.LastActive, FakeCapabilityDescriptors{D: d},
	)
}

type FakeCapabilityProvider struct {
	Id  string
	Err error
}

func (p FakeCapabilityProvider) LastActive(
	_ context.Context,
	_ string,
) (
	string,
	error,
) {
	return p.Id, p.Err
}

type FakeCapabilityDescriptors struct {
	D   *spawn.AliasDescriptor
	Err error
}

func (d FakeCapabilityDescriptors) Get(
	_ context.Context,
	_ string,
) (
	*spawn.AliasDescriptor,
	error,
) {
	return d.D, d.Err
}

func CapabilityRecords(
	surface string,
) *FakeRecords {
	return &FakeRecords{Records: map[string]record.Record{
		"t1": {ID: "t1", ProviderID: "codex", Surface: surface},
	}}
}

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
