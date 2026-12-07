package manifest_test

import (
	"testing"
)

func TestValidateFiles(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "digest not hex", old: "  extension.wasm: 62d7", replacement: "  extension.wasm: zzd7", key: "files.extension.wasm"},
		{name: "digest too short", old: "extension.wasm: 62d720f3a0aa277e7fabc0b9b97bcc085ac892a03fc054c59bf759d0f7fc90e9", replacement: "extension.wasm: 62d720", key: "files.extension.wasm"},
		{name: "manifest lists itself", old: "  extension.wasm: ", replacement: `  crowbar.extension.yaml: 62d720f3a0aa277e7fabc0b9b97bcc085ac892a03fc054c59bf759d0f7fc90e9
  extension.wasm: `, key: "files.crowbar.extension.yaml"},
		{name: "absolute path", old: "  extension.wasm: ", replacement: `  /tmp/x: 62d720f3a0aa277e7fabc0b9b97bcc085ac892a03fc054c59bf759d0f7fc90e9
  extension.wasm: `, key: "files./tmp/x"},
		{name: "parent path", old: "  extension.wasm: ", replacement: `  ../x: 62d720f3a0aa277e7fabc0b9b97bcc085ac892a03fc054c59bf759d0f7fc90e9
  extension.wasm: `, key: "files.../x"},
		{name: "unclean path", old: "  extension.wasm: ", replacement: `  ui/./x: 62d720f3a0aa277e7fabc0b9b97bcc085ac892a03fc054c59bf759d0f7fc90e9
  extension.wasm: `, key: "files.ui/./x"},
		{name: "entry outside ui", old: "entry: ui/index.html#review", replacement: "entry: tools/branch_out.schema.json#review", key: "contributes.ide-tabs[0].entry"},
		{name: "entry not listed", old: "entry: ui/index.html#review", replacement: "entry: ui/missing.html#review", key: "contributes.ide-tabs[0].entry"},
	})
}
