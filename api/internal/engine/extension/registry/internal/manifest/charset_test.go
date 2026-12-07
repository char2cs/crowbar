package manifest_test

import (
	"testing"
)

func TestCharset(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "identifier with upper case", old: "id: git\nname", replacement: "id: gIt\nname", key: "id"},
		{name: "identifier with underscore", old: "id: git\nname", replacement: "id: g_t\nname", key: "id"},
		{name: "identifier empty", old: "id: git\nname", replacement: `id: ""` + "\nname", key: "id"},
		{name: "tool name with upper case", old: "name: branch_out", replacement: "name: branchOut", key: "contributes.tools[0].name"},
		{name: "token with space", old: "{ id: git.retry,", replacement: `{ id: "git retry",`, key: "contributes.actions[1].id"},
		{name: "host with underscore", old: "net: [avatars.githubusercontent.com]", replacement: "net: [a_b.example.com]", key: "grants.net"},
		{name: "host with trailing dot", old: "net: [avatars.githubusercontent.com]", replacement: `net: ["example.com."]`, key: "grants.net"},
		{name: "env starting with digit", old: "env: [GIT_OPTIONAL_LOCKS]", replacement: "env: [1GIT]", key: "grants.process.git.env"},
		{name: "digest with upper case", old: "62d720f3a0aa277e7fabc0b9b97bcc085ac892a03fc054c59bf759d0f7fc90e9", replacement: "62D720F3A0AA277E7FABC0B9B97BCC085AC892A03FC054C59BF759D0F7FC90E9", key: "files.extension.wasm"},
	})
}
