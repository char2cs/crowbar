package manifest_test

import (
	"testing"
)

func TestValidateGrants(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "program with relative path", old: "program: git,  deny-args", replacement: "program: ./git,  deny-args", key: "grants.process.git.program"},
		{name: "program with absolute path", old: "program: gh,", replacement: "program: /tmp/x,", key: "grants.process.gh.program"},
		{name: "program empty", old: "program: glab,", replacement: `program: "",`, key: "grants.process.glab.program"},
		{name: "program current directory", old: "program: glab,", replacement: `program: ".",`, key: "grants.process.glab.program"},
		{name: "empty deny arg", old: `"--config-env"]`, replacement: `"--config-env", ""]`, key: "grants.process.git.deny-args"},
		{name: "allow config without equals", old: `["core.quotePath=false"]`, replacement: `["core.quotePath"]`, key: "grants.process.git.allow-config"},
		{name: "env name with dash", old: "env: [GIT_OPTIONAL_LOCKS]", replacement: "env: [GIT-OPTIONAL]", key: "grants.process.git.env"},
		{name: "env repeated", old: "env: [GIT_OPTIONAL_LOCKS]", replacement: "env: [A, A]", key: "grants.process.git.env"},
		{name: "template name with space", old: "      gh:   {", replacement: `      "g h":   {`, key: "grants.process.g h"},
		{name: "net host with scheme", old: "net: [avatars.githubusercontent.com]", replacement: `net: ["https://example.com"]`, key: "grants.net"},
		{name: "net host with wildcard", old: "net: [avatars.githubusercontent.com]", replacement: `net: ["*.example.com"]`, key: "grants.net"},
		{name: "net host repeated", old: "net: [avatars.githubusercontent.com]", replacement: "net: [example.com, example.com]", key: "grants.net"},
		{name: "net empty", old: "net: [avatars.githubusercontent.com]", replacement: "net: []", key: "grants.net"},
	})
}
