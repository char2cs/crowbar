package manifest_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func TestValidateInterop(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "provides without version", old: "provides: []", replacement: "provides: [crowbar:forge/hosting]", key: "provides"},
		{name: "provides without namespace", old: "provides: []", replacement: "provides: [forge/hosting@1.0.0]", key: "provides"},
		{name: "provides repeated", old: "provides: []", replacement: "provides: [crowbar:forge/hosting@1.0.0, crowbar:forge/hosting@1.0.0]", key: "provides"},
		{name: "provides without interface file", old: "provides: []", replacement: "provides: [crowbar:forge/hosting@1.0.0]", key: "provides"},
		{name: "uses without interface", old: "uses: []", replacement: "uses: [{ iface: hosting@1.0.0 }]", key: "uses[0].iface"},
		{name: "uses unknown key", old: "uses: []", replacement: "uses: [{ iface: crowbar:forge/hosting@1.0.0, optional: true }]", key: "optional"},
		{name: "uses repeated", old: "uses: []", replacement: "uses: [{ iface: crowbar:forge/hosting@1.0.0 }, { iface: crowbar:forge/hosting@1.0.0 }]", key: "uses"},
	})
}

func TestInterfaceFile(t *testing.T) {
	assert.Equal(t, "interfaces/hosting.json", manifest.InterfaceFile("crowbar:forge/hosting@1.0.0"))
}
