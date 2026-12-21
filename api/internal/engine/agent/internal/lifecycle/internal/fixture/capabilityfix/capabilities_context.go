package capabilityfix

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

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
) *preparefix.FakeRecords {
	return &preparefix.FakeRecords{Records: map[string]record.Record{
		"t1": {ID: "t1", ProviderID: "codex", Surface: surface},
	}}
}

func NewCapabilities(
	surface string,
	d *spawn.AliasDescriptor,
) capability.CapabilitiesContext {
	return capability.NewCapabilitiesContext(
		CapabilityRecords(surface), FakeCapabilityProvider{Id: "codex"}, FakeCapabilityDescriptors{D: d},
	)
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
