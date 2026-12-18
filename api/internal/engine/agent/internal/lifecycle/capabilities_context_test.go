package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type fakeCapabilityProvider struct {
	id  string
	err error
}

func (p fakeCapabilityProvider) LastActive(
	_ context.Context,
	_ string,
) (
	string,
	error,
) {
	return p.id, p.err
}

type fakeCapabilityDescriptors struct {
	d   *spawn.AliasDescriptor
	err error
}

func (d fakeCapabilityDescriptors) Get(
	_ context.Context,
	_ string,
) (
	*spawn.AliasDescriptor,
	error,
) {
	return d.d, d.err
}

func capabilityRecords(
	surface string,
) *fakeRecords {
	return &fakeRecords{records: map[string]record.Record{
		"t1": {ID: "t1", ProviderID: "codex", Surface: surface},
	}}
}

func newCapabilities(
	surface string,
	d *spawn.AliasDescriptor,
) *lifecycle.CapabilitiesContext {
	return lifecycle.NewCapabilitiesContext(
		capabilityRecords(surface), fakeCapabilityProvider{id: "codex"}, fakeCapabilityDescriptors{d: d},
	)
}

func requireFailure(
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

type capabilitiesCase struct {
	name     string
	threadID string
	provider fakeCapabilityProvider
	resolver fakeCapabilityDescriptors
	wantErr  string
}

func (c capabilitiesCase) run(
	t *testing.T,
	d *spawn.AliasDescriptor,
) {
	t.Helper()
	view, err := lifecycle.NewCapabilitiesContext(capabilityRecords("chat"), c.provider, c.resolver).
		Of(context.Background(), c.threadID)
	requireFailure(t, err, c.wantErr)
	if c.wantErr != "" {
		return
	}
	require.Equal(t, c.threadID, view.Record.ID)
	require.Same(t, d, view.Descriptor)
}

func TestCapabilitiesContextOf(t *testing.T) {
	d := &spawn.AliasDescriptor{ID: "codex"}
	failure := errors.New("boom")
	good := fakeCapabilityProvider{id: "codex"}
	tests := []capabilitiesCase{
		{name: "resolved", threadID: "t1", provider: good, resolver: fakeCapabilityDescriptors{d: d}},
		{name: "unknown thread", threadID: "nope", provider: good, resolver: fakeCapabilityDescriptors{d: d}, wantErr: "thread: "},
		{name: "provider unknown", threadID: "t1", provider: fakeCapabilityProvider{err: failure}, resolver: fakeCapabilityDescriptors{d: d}, wantErr: "provider: boom"},
		{name: "descriptor missing", threadID: "t1", provider: good, resolver: fakeCapabilityDescriptors{err: failure}, wantErr: "resolve descriptor: boom"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t, d)
		})
	}
}
