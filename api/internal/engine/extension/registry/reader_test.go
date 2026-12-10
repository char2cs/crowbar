package registry_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestReaderReadsTheOfferTheAskAndTheStorageVersion(t *testing.T) {
	e := newEnrolment(t)
	e.pack.version = "1.1.0"

	offer, ask, storage, err := registry.NewReader(e.pack).Read(bundle.Unpacked{ID: gitID, Version: "1.1.0"})

	require.NoError(t, err)
	assert.Equal(t, gitID, offer.ID)
	assert.Equal(t, 1, storage)
	assert.Contains(t, ask.Capabilities, registry.ProcessCapability("glab"))
	assert.Contains(t, ask.Capabilities, registry.NetCapability("avatars.githubusercontent.com"))
	assert.Contains(t, ask.Capabilities, capMCP)
	assert.Len(t, ask.Tools, 8)
	assert.Len(t, offer.Tools, 8)
}

func TestReaderRefusesAnUnreadablePackage(t *testing.T) {
	e := newEnrolment(t)
	e.pack.err = errRead

	_, _, _, err := registry.NewReader(e.pack).Read(bundle.Unpacked{ID: gitID, Version: "1.0.0"})

	require.ErrorIs(t, err, errRead)
}
