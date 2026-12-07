package manifest_test

import (
	"testing"
)

func TestGrantsDecoding(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "grants not a list", old: `grants:
  - process:`, replacement: `grants: {}
xgrants:
  - process:`, key: "grants"},
		{name: "unknown flag grant", old: `  - mcp
`, replacement: `  - mcp
  - root
`, key: "grants[5]"},
		{name: "flag granted twice", old: `  - mcp
`, replacement: `  - mcp
  - mcp
`, key: "grants[5]"},
		{name: "unknown keyed grant", old: `  - agents: start
`, replacement: `  - agents: start
  - root: all
`, key: "grants.root"},
		{name: "keyed grant with two keys", old: `  - agents: start
`, replacement: `  - { agents: start, fs: read }
`, key: "grants[3]"},
		{name: "process granted twice", old: `  - agents: start
`, replacement: `  - agents: start
  - process: { x: { program: x } }
`, key: "grants.process"},
		{name: "net granted twice", old: `  - agents: start
`, replacement: `  - agents: start
  - net: [example.com]
`, key: "grants.net"},
		{name: "fs granted twice", old: `  - agents: start
`, replacement: `  - agents: start
  - fs: read
`, key: "grants.fs"},
		{name: "fs with unknown access", old: "  - fs: read-write", replacement: "  - fs: write", key: "grants.fs"},
		{name: "fs not a scalar", old: "  - fs: read-write", replacement: "  - fs: [read]", key: "grants.fs"},
		{name: "agents with unknown access", old: "  - agents: start", replacement: "  - agents: stop", key: "grants.agents"},
		{name: "template with unknown key", old: "env: [GIT_OPTIONAL_LOCKS] }", replacement: "env: [GIT_OPTIONAL_LOCKS], bogus: 1 }", key: "grants.process.bogus"},
		{name: "net not a list of hosts", old: "  - net: [avatars.githubusercontent.com]", replacement: "  - net: {a: b}", key: "grants.net"},
	})
}
