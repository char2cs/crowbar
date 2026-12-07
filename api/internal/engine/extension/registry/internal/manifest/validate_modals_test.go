package manifest_test

import (
	"testing"
)

func TestValidateModals(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "modal with unknown size", old: `size: small, params: [folder] }
    - { id: remove-repo`, replacement: `size: huge, params: [folder] }
    - { id: remove-repo`, key: "contributes.modals[0].size"},
		{name: "modal with unknown param", old: `params: [folder] }
    - { id: remove-repo`, replacement: `params: [file] }
    - { id: remove-repo`, key: "contributes.modals[0].params"},
		{name: "modal without title", old: "title: Discard worktree,", replacement: `title: "",`, key: "contributes.modals[0].title"},
		{name: "modal entry not listed", old: "entry: ui/index.html#discard", replacement: "entry: ui/none.html#discard", key: "contributes.modals[0].entry"},
		{name: "modal repeated", old: "  commands:\n", replacement: "    - { id: discard, title: Again, entry: ui/index.html#discard, size: small }\n  commands:\n", key: "contributes.modals"},
		{name: "block renderer without lang", old: "views:    []", replacement: `views:    []
  block-renderers: [{ lang: "", entry: ui/index.html#x }]`, key: "contributes.block-renderers[0].lang"},
		{name: "block renderer repeated", old: "views:    []", replacement: `views:    []
  block-renderers: [{ lang: a, entry: ui/index.html#x }, { lang: a, entry: ui/index.html#y }]`, key: "contributes.block-renderers"},
		{name: "settings page not listed", old: "views:    []", replacement: `views:    []
  settings-page: ui/none.html#settings`, key: "contributes.settings-page"},
	})
}
