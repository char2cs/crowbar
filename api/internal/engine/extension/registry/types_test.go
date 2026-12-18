package registry_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestCapabilityNames(t *testing.T) {
	tests := []struct {
		name string
		got  registry.Capability
		want string
	}{
		{name: "process", got: registry.ProcessCapability("git"), want: "process:git"},
		{name: "net", got: registry.NetCapability("example.com"), want: "net:example.com"},
		{name: "use", got: registry.UseCapability("crowbar:forge/hosting"), want: "use:crowbar:forge/hosting"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, string(tt.got))
		})
	}
}

func TestDecodeReadsTheUnpackSpec(t *testing.T) {
	spec, err := registry.Decode(gitManifest(t, "1.0.0", func(text string) string { return text }))

	require.NoError(t, err)
	assert.Equal(t, "git", spec.ID)
	assert.Equal(t, "1.0.0", spec.Version)
	assert.Equal(t, "extension.wasm", spec.Wasm)
	assert.Contains(t, spec.Files, "ui/index.html")
}

func TestDecodeRefusesABadManifest(t *testing.T) {
	_, err := registry.Decode([]byte("manifest: 1\n"))

	require.Error(t, err)
}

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
