package manifest_test

import (
	"testing"
)

func TestValidateSettings(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "key outside the extension", old: "key: git.compactGitStatusBadges", replacement: "key: other.compact", key: "contributes.settings[0].key"},
		{name: "key without name", old: "key: git.compactGitStatusBadges", replacement: "key: git.", key: "contributes.settings[0].key"},
		{name: "key repeated", old: "key: git.showGitStatusInFileTree", replacement: "key: git.compactGitStatusBadges", key: "contributes.settings"},
		{name: "setting without title", old: "title: Compact Git Status Badges,", replacement: `title: "",`, key: "contributes.settings[0].title"},
		{name: "unknown type", old: "type: boolean, default: false", replacement: "type: color, default: false", key: "contributes.settings[0].type"},
		{name: "unknown scope", old: "default: false, scope: global", replacement: "default: false, scope: user", key: "contributes.settings[0].scope"},
		{name: "boolean default as string", old: "type: boolean, default: false", replacement: `type: boolean, default: "no"`, key: "contributes.settings[0].default"},
		{name: "number default as boolean", old: "type: boolean, default: false", replacement: "type: number, default: false", key: "contributes.settings[0].default"},
		{name: "string default as number", old: "type: boolean, default: false", replacement: "type: string, default: 3", key: "contributes.settings[0].default"},
	})
}
