package manifest_test

import (
	"testing"
)

func TestValidate_ReportsTheFirstProblemInDeclarationOrder(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "identity before files", old: "id: git\nname: Git", replacement: "id: Git\nname: Git", key: "id"},
		{name: "files before grants", old: "  extension.wasm: 62d7", replacement: "  extension.wasm: zz", key: "files.extension.wasm"},
		{name: "grants before contributions", old: "program: gh,", replacement: "program: /gh,", key: "grants.process.gh.program"},
	})
}
