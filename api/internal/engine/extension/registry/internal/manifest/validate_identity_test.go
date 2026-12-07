package manifest_test

import (
	"testing"
)

func TestValidateIdentity(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "schema version zero", old: "manifest: 1", replacement: "manifest: 0", key: "manifest"},
		{name: "id uppercase", old: `id: git
name`, replacement: `id: Git
name`, key: "id"},
		{name: "id starts with digit", old: `id: git
name`, replacement: `id: 1git
name`, key: "id"},
		{name: "missing name", old: `name: Git
`, replacement: `name: ""
`, key: "name"},
		{name: "missing author", old: `author: Crowbar
`, replacement: `author: ""
`, key: "author"},
		{name: "missing description", old: "description: Branches, worktrees and branch review for your threads.", replacement: `description: ""`, key: "description"},
		{name: "multi line description", old: "description: Branches, worktrees and branch review for your threads.", replacement: `description: "one\ntwo"`, key: "description"},
		{name: "version without patch", old: "version: 1.0.0", replacement: "version: 1.0", key: "version"},
		{name: "version with letters", old: "version: 1.0.0", replacement: "version: 1.0.x", key: "version"},
		{name: "negative storage version", old: "storage-version: 1", replacement: "storage-version: -1", key: "storage-version"},
	})
}
