package compaction

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

func LiveWith(
	t *testing.T,
	runners []model.Runner,
) table.Table[runnerexit.Exit] {
	t.Helper()
	live := table.NewTable[runnerexit.Exit]()
	for _, runner := range runners {
		require.NoError(t, live.Add(runner))
	}
	return live
}

func NewConns() registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]] {
	return registry.NewConns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]()
}

type FakePrompts struct {
	Err       error
	Texts     []string
	RequestID []string
}

func (p *FakePrompts) Submit(
	_ context.Context,
	_ string,
	text string,
	requestID string,
) error {
	p.Texts = append(p.Texts, text)
	p.RequestID = append(p.RequestID, requestID)
	return p.Err
}

type FakeCalls struct {
	Wire    string
	Payload map[string]string
	Ok      bool
	Kinds   []string
	Values  []map[string]string
}

func (c *FakeCalls) OutboundCall(
	_ *spawn.AliasDescriptor,
	kind string,
	values map[string]string,
) (
	string,
	map[string]string,
	bool,
) {
	c.Kinds = append(c.Kinds, kind)
	c.Values = append(c.Values, values)
	return c.Wire, c.Payload, c.Ok
}

func NewCapabilities(
	surface string,
	d *spawn.AliasDescriptor,
) capability.Lookup {
	return capability.NewLookup(
		CapabilityRecords(surface), FakeCapabilityProvider{Id: "codex"}.LastActive, FakeCapabilityDescriptors{D: d},
	)
}

func CapabilityRecords(
	surface string,
) *FakeRecords {
	return &FakeRecords{Records: map[string]modelrecord.Record{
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
	found, ok := r.Records[id]
	if !ok {
		return modelrecord.Record{}, errors.New("no such thread")
	}
	return found, nil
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
