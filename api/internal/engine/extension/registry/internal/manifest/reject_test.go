package manifest_test

import (
	"testing"
)

func TestReject_KeysName(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "indexed list item", old: "{ id: pr-sweep,", replacement: `{ id: "",`, key: "schedule[1].id"},
		{name: "member of a list item", old: "label: GitHub,", replacement: `label: "",`, key: "contributes.folders.icon-sources[0].label"},
		{name: "member of a map", old: "extension.wasm: 62d7", replacement: "extension.wasm: zz", key: "files.extension.wasm"},
	})
}
