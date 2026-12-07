package manifest_test

import (
	"testing"
)

func TestValidateActions(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "action id with space", old: "{ id: git.detach,", replacement: `{ id: "git detach",`, key: "contributes.actions[0].id"},
		{name: "unknown surface", old: "surface: space, placement: menu, label: Import a Repo", replacement: "surface: toolbar, placement: menu, label: Import a Repo", key: "contributes.actions[8].surface"},
		{name: "unknown placement", old: "placement: hover, icon: arrow-clockwise", replacement: "placement: float, icon: arrow-clockwise", key: "contributes.actions[1].placement"},
		{name: "unknown state rule", old: "label: Retry,  on: stated", replacement: "label: Retry,  on: never", key: "contributes.actions[1].on"},
		{name: "missing label", old: "label: Retry,", replacement: `label: "",`, key: "contributes.actions[1].label"},
		{name: "order without entry", old: "order: before:new-folder", replacement: `order: "before:"`, key: "contributes.actions[8].order"},
		{name: "order without before", old: "order: before:new-folder", replacement: "order: after:new-folder", key: "contributes.actions[8].order"},
		{name: "directory input without submit", old: "title: Add repository, submit: Add repository", replacement: `title: Add repository, submit: ""`, key: "contributes.actions[8].input.submit"},
		{name: "confirm without body", old: "confirm-label: Detach", replacement: `confirm-label: ""`, key: "contributes.actions[0].confirm.confirm-label"},
		{name: "parent missing", old: "{ id: git.lock,    surface: row, placement: menu,", replacement: "{ id: git.lock, parent: git.nothing, surface: row, placement: menu,", key: "contributes.actions[4].parent"},
		{name: "parent on hover", old: "{ id: git.retry,   surface: row, placement: hover,", replacement: "{ id: git.retry, parent: git.lock, surface: row, placement: hover,", key: "contributes.actions[1].parent"},
		{name: "parent that has a parent", old: "{ id: git.lock,    surface: row, placement: menu, label: Lock,   on: stated }\n    - { id: git.unlock,  surface: row, placement: menu,", replacement: "{ id: git.lock, parent: git.import-branches, surface: row, placement: menu, label: Lock,   on: stated }\n    - { id: git.unlock, parent: git.lock, surface: row, placement: menu,", key: "contributes.actions[5].parent"},
	})
}
