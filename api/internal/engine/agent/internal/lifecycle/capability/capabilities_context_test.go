package capability_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/capabilityfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type capabilitiesCase struct {
	name     string
	threadID string
	provider capabilityfix.FakeCapabilityProvider
	resolver capabilityfix.FakeCapabilityDescriptors
	wantErr  string
}

func (c capabilitiesCase) run(
	t *testing.T,
	d *spawn.AliasDescriptor,
) {
	t.Helper()
	view, err := capability.NewCapabilitiesContext(capabilityfix.CapabilityRecords("chat"), c.provider, c.resolver).
		Of(context.Background(), c.threadID)
	capabilityfix.RequireFailure(t, err, c.wantErr)
	if c.wantErr != "" {
		return
	}
	require.Equal(t, c.threadID, view.Record.ID)
	require.Same(t, d, view.Descriptor)
}

func TestCapabilitiesContextOf(t *testing.T) {
	d := &spawn.AliasDescriptor{ID: "codex"}
	failure := errors.New("boom")
	good := capabilityfix.FakeCapabilityProvider{Id: "codex"}
	tests := []capabilitiesCase{
		{name: "resolved", threadID: "t1", provider: good, resolver: capabilityfix.FakeCapabilityDescriptors{D: d}},
		{name: "unknown thread", threadID: "nope", provider: good, resolver: capabilityfix.FakeCapabilityDescriptors{D: d}, wantErr: "thread: "},
		{name: "provider unknown", threadID: "t1", provider: capabilityfix.FakeCapabilityProvider{Err: failure}, resolver: capabilityfix.FakeCapabilityDescriptors{D: d}, wantErr: "provider: boom"},
		{name: "descriptor missing", threadID: "t1", provider: good, resolver: capabilityfix.FakeCapabilityDescriptors{Err: failure}, wantErr: "resolve descriptor: boom"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t, d)
		})
	}
}
