package manifest_test

import (
	"testing"
)

func TestValidateWorld(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "world of another name", old: "world: crowbar:extension/extension@1.0.0", replacement: "world: crowbar:other/extension@1.0.0", key: "world"},
		{name: "world without version", old: "world: crowbar:extension/extension@1.0.0", replacement: "world: crowbar:extension/extension", key: "world"},
		{name: "world older than supported", old: "world: crowbar:extension/extension@1.0.0", replacement: "world: crowbar:extension/extension@0.9.0", key: "world"},
		{name: "wasm not listed", old: "wasm: extension.wasm", replacement: "wasm: other.wasm", key: "wasm"},
		{name: "ui without trailing slash", old: "ui: ui/", replacement: "ui: ui", key: "ui"},
		{name: "ui escaping the package", old: "ui: ui/", replacement: "ui: ../ui/", key: "ui"},
	})
}
