package manifest_test

import (
	"testing"
)

func TestRequire_Fields(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "blank name", old: "name: Git\n", replacement: `name: "   "` + "\n", key: "name"},
		{name: "empty icon source id", old: "{ id: forge,", replacement: `{ id: "",`, key: "contributes.folders.icon-sources[0].id"},
		{name: "empty modal id", old: "  commands:\n", replacement: "    - { id: \"\", title: Extra, entry: ui/index.html#discard, size: small }\n  commands:\n", key: "contributes.modals[2].id"},
	})
}

func TestRequire_OneOf(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "fs access", old: "fs: read-write", replacement: "fs: all", key: "grants.fs"},
		{name: "modal size", old: "size: small, params: [folder] }\n    - { id: remove-repo", replacement: "size: tiny, params: [folder] }\n    - { id: remove-repo", key: "contributes.modals[0].size"},
	})
}
