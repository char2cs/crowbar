package manifest_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func TestValidate_ReportsTheFirstProblemInDeclarationOrder(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "identity before files", old: "id: git\nname: Git", replacement: "id: Git\nname: Git", key: "id"},
		{name: "files before grants", old: "  extension.wasm: 62d7", replacement: "  extension.wasm: zz", key: "files.extension.wasm"},
		{name: "grants before contributions", old: "program: gh,", replacement: "program: /gh,", key: "grants.process.gh.program"},
	})
}

func TestBadPackage_NamesTheKeyAndTheReason(t *testing.T) {
	_, err := manifest.Parse(edited(t, "program: gh,", "program: ./gh,"))

	require.ErrorIs(t, err, manifest.ErrBadPackage)
	assert.Contains(t, err.Error(), "grants.process.gh.program")
	assert.Contains(t, err.Error(), "bare program name")
}

func TestBadPackage_IsNotNeedsNewer(t *testing.T) {
	err := manifest.BadPackage{Key: "id", Reason: "is required"}

	require.ErrorIs(t, err, manifest.ErrBadPackage)
	require.NotErrorIs(t, err, manifest.ErrNeedsNewer)
	assert.Equal(t, "bad package: id: is required", err.Error())
}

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

func TestDuplicates(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "repeated host", old: "net: [avatars.githubusercontent.com]", replacement: "net: [a.example.com, a.example.com]", key: "grants.net"},
		{name: "repeated schedule id", old: "{ id: origin-sync,", replacement: "{ id: forge-poll,", key: "schedule"},
		{name: "repeated tool", old: "name: get_review_scope", replacement: "name: branch_out", key: "contributes.tools"},
	})
}

func TestGate_NeedsNewer(t *testing.T) {
	tests := []struct {
		name        string
		old         string
		replacement string
		key         string
	}{
		{name: "newer manifest version", old: "manifest: 2", replacement: "manifest: 3", key: "manifest"},
		{name: "newer manifest with keys this Crowbar does not know", old: "manifest: 2", replacement: "manifest: 3\nfuture: true", key: "manifest"},
		{name: "newer world patch", old: "extension@1.1.0", replacement: "extension@1.1.1", key: "world"},
		{name: "newer world minor", old: "extension@1.1.0", replacement: "extension@1.2.0", key: "world"},
		{name: "newer world major", old: "extension@1.1.0", replacement: "extension@2.0.0", key: "world"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := manifest.Parse(edited(t, tc.old, tc.replacement))

			require.ErrorIs(t, err, manifest.ErrNeedsNewer)
			require.NotErrorIs(t, err, manifest.ErrBadPackage)
			var newer manifest.NeedsNewer
			require.ErrorAs(t, err, &newer)
			assert.Equal(t, tc.key, newer.Key)
		})
	}
}

func TestGate_IgnoresWorldsItCannotRead(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "world of another package", old: "crowbar:extension/extension@1.1.0", replacement: "crowbar:other/extension@9.0.0", key: "world"},
		{name: "manifest not a number", old: "manifest: 2", replacement: "manifest: one", key: "line 1"},
	})
}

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

func TestNeedsNewer_IsADistinctClass(t *testing.T) {
	err := manifest.NeedsNewer{Key: "world", Reason: "too new"}

	require.ErrorIs(t, err, manifest.ErrNeedsNewer)
	require.NotErrorIs(t, err, manifest.ErrBadPackage)
	assert.Equal(t, "needs a newer Crowbar: world: too new", err.Error())
}

func TestReject_KeysName(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "indexed list item", old: "{ id: pr-sweep,", replacement: `{ id: "",`, key: "schedule[1].id"},
		{name: "member of a list item", old: "label: GitHub,", replacement: `label: "",`, key: "contributes.folders.icon-sources[0].label"},
		{name: "member of a map", old: "extension.wasm: 62d7", replacement: "extension.wasm: zz", key: "files.extension.wasm"},
	})
}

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

func TestValidateAttachments(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "attachment without mime", old: "views:    []", replacement: `views:    []
  attachment-types: [{ id: a, title: A, icon: x, mime: [], open: git.status }]`, key: "contributes.attachment-types[0].mime"},
		{name: "attachment mime without slash", old: "views:    []", replacement: `views:    []
  attachment-types: [{ id: a, title: A, icon: x, mime: [png], open: git.status }]`, key: "contributes.attachment-types[0].mime"},
		{name: "attachment without open", old: "views:    []", replacement: `views:    []
  attachment-types: [{ id: a, title: A, icon: x, mime: [image/png], open: "" }]`, key: "contributes.attachment-types[0].open"},
		{name: "attachment repeated", old: "views:    []", replacement: `views:    []
  attachment-types: [{ id: a, title: A, icon: x, mime: [image/png], open: git.status }, { id: a, title: B, icon: x, mime: [image/png], open: git.status }]`, key: "contributes.attachment-types"},
	})
}

func TestValidateCommands(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "command id with space", old: "{ id: git.openReview,", replacement: `{ id: "git open",`, key: "contributes.commands[0].id"},
		{name: "command without title", old: "title: Open branch review,", replacement: `title: "",`, key: "contributes.commands[0].title"},
		{name: "command with unknown when", old: "title: Open branch review, when: thread", replacement: "title: Open branch review, when: always", key: "contributes.commands[0].when"},
	})
}

func TestValidateDeclared(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "unknown decoration surface", old: "decorations: [row.subtitle,", replacement: "decorations: [row.nothing,", key: "contributes.decorations"},
		{name: "decoration repeated", old: "decorations: [row.subtitle, row.badges,", replacement: "decorations: [row.subtitle, row.subtitle, row.badges,", key: "contributes.decorations"},
		{name: "unknown slot", old: "slots:       [new-thread.footer]", replacement: "slots:       [composer.top]", key: "contributes.slots"},
		{name: "unknown constraint", old: "constraints: [move, file-write]", replacement: "constraints: [move, copy]", key: "contributes.constraints"},
		{name: "handler with space", old: "handlers: [git.new-thread,", replacement: `handlers: ["git new",`, key: "contributes.handlers"},
	})
}

func TestValidateEvents(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "empty subscription", old: "subscribe: [space.opened,", replacement: `subscribe: ["", space.opened,`, key: "events.subscribe"},
		{name: "repeated subscription", old: "subscribe: [space.opened,", replacement: "subscribe: [space.opened, space.opened,", key: "events.subscribe"},
		{name: "empty watch ignore", old: `watch-ignore: [".git/objects/**",`, replacement: `watch-ignore: ["",`, key: "events.watch-ignore"},
		{name: "emit of another extension", old: "emit:      [git.review-changed]", replacement: "emit:      [other.review-changed]", key: "events.emit"},
		{name: "emit without name", old: "emit:      [git.review-changed]", replacement: "emit:      [git.]", key: "events.emit"},
		{name: "emit without schema", old: "emit:      [git.review-changed]", replacement: "emit:      [git.review-opened]", key: "events.emit"},
		{name: "emit repeated", old: "emit:      [git.review-changed]", replacement: "emit:      [git.review-changed, git.review-changed]", key: "events.emit"},
	})
}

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

func TestValidateFolders(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "icon source without label", old: "label: GitHub, ", replacement: `label: "", `, key: "contributes.folders.icon-sources[0].label"},
		{name: "icon source repeated", old: "icon-sources: [{ id: forge, label: GitHub, icon: star }]", replacement: "icon-sources: [{ id: forge, label: GitHub, icon: star }, { id: forge, label: Other, icon: star }]", key: "contributes.folders.icon-sources"},
	})
}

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

func TestValidateIdentity(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "schema version zero", old: "manifest: 2", replacement: "manifest: 0", key: "manifest"},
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

func TestValidateInterop(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "provides without version", old: "provides: []", replacement: "provides: [crowbar:forge/hosting]", key: "provides"},
		{name: "provides without namespace", old: "provides: []", replacement: "provides: [forge/hosting@1.0.0]", key: "provides"},
		{name: "provides repeated", old: "provides: []", replacement: "provides: [crowbar:forge/hosting@1.0.0, crowbar:forge/hosting@1.0.0]", key: "provides"},
		{name: "provides without interface file", old: "provides: []", replacement: "provides: [crowbar:forge/hosting@1.0.0]", key: "provides"},
		{name: "uses without interface", old: "uses: []", replacement: "uses: [{ iface: hosting@1.0.0 }]", key: "uses[0].iface"},
		{name: "uses unknown key", old: "uses: []", replacement: "uses: [{ iface: crowbar:forge/hosting@1.0.0, optional: true }]", key: "optional"},
		{name: "uses repeated", old: "uses: []", replacement: "uses: [{ iface: crowbar:forge/hosting@1.0.0 }, { iface: crowbar:forge/hosting@1.0.0 }]", key: "uses"},
	})
}

func TestValidateLimits(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "memory above maximum", old: `storage-version: 1
`, replacement: `storage-version: 1
limits: { memory-mib: 257 }
`, key: "limits.memory-mib"},
		{name: "negative memory", old: `storage-version: 1
`, replacement: `storage-version: 1
limits: { memory-mib: -1 }
`, key: "limits.memory-mib"},
		{name: "cpu above maximum", old: `storage-version: 1
`, replacement: `storage-version: 1
limits: { cpu-ms: { mcp-call: 150001 } }
`, key: "limits.cpu-ms.mcp-call"},
		{name: "cpu of zero", old: `storage-version: 1
`, replacement: `storage-version: 1
limits: { cpu-ms: { mcp-call: 0 } }
`, key: "limits.cpu-ms.mcp-call"},
		{name: "cpu for migrate", old: `storage-version: 1
`, replacement: `storage-version: 1
limits: { cpu-ms: { migrate: 5000 } }
`, key: "limits.cpu-ms.migrate"},
		{name: "unknown limit", old: `storage-version: 1
`, replacement: `storage-version: 1
limits: { disk-mib: 5 }
`, key: "disk-mib"},
	})
}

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

func TestValidateOpens(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "modal not declared", old: "opens: { modal: discard,", replacement: "opens: { modal: nothing,", key: "contributes.actions[2].opens.modal"},
		{name: "ide tab not declared", old: "opens: { ide-tab: review }", replacement: "opens: { ide-tab: nothing }", key: "contributes.commands[0].opens.ide-tab"},
		{name: "sidebar not declared", old: "opens: { sidebar: changes }", replacement: "opens: { sidebar: nothing }", key: "contributes.commands[1].opens.sidebar"},
		{name: "new thread with unknown mode", old: `opens: { new-thread: { mode: import } } }
    - { id: git.lock`, replacement: `opens: { new-thread: { mode: clone } } }
    - { id: git.lock`, key: "contributes.actions[3].opens.new-thread.mode"},
		{name: "opens nothing", old: "opens: { ide-tab: review }", replacement: "opens: {}", key: "contributes.commands[0].opens"},
		{name: "opens two targets", old: "opens: { ide-tab: review }", replacement: "opens: { ide-tab: review, sidebar: changes }", key: "contributes.commands[0].opens"},
		{name: "on close without modal", old: "opens: { ide-tab: review }", replacement: "opens: { ide-tab: review, on-close: git.status }", key: "contributes.commands[0].opens"},
		{name: "command opening a modal", old: "opens: { ide-tab: review }", replacement: "opens: { modal: discard }", key: "contributes.commands[0].opens.modal"},
	})
}

func TestValidatePages(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "ide tab without title", old: "title: Branch review,", replacement: `title: "",`, key: "contributes.ide-tabs[0].title"},
		{name: "ide tab with unknown when", old: "entry: ui/index.html#review, when: thread", replacement: "entry: ui/index.html#review, when: never", key: "contributes.ide-tabs[0].when"},
		{name: "ide tab repeated", old: "ide-tabs: [{ id: review, title: Branch review, icon: git-pull-request, entry: ui/index.html#review, when: thread }]", replacement: "ide-tabs: [{ id: review, title: A, icon: x, entry: ui/index.html#review, when: thread }, { id: review, title: B, icon: x, entry: ui/index.html#review, when: any }]", key: "contributes.ide-tabs"},
		{name: "view with unknown target", old: "views:    []", replacement: "views:    [{ id: v, entry: ui/index.html#v, for: space }]", key: "contributes.views[0].for"},
		{name: "view without id", old: "views:    []", replacement: `views:    [{ id: "", entry: ui/index.html#v, for: folder }]`, key: "contributes.views[0].id"},
		{name: "two thread views", old: "views:    []", replacement: "views:    [{ id: a, entry: ui/index.html#a, for: thread }, { id: b, entry: ui/index.html#b, for: thread }]", key: "contributes.views"},
		{name: "view repeated", old: "views:    []", replacement: "views:    [{ id: a, entry: ui/index.html#a, for: folder }, { id: a, entry: ui/index.html#b, for: folder }]", key: "contributes.views"},
		{name: "sidebar without icon", old: "icon: git-diff,", replacement: `icon: "",`, key: "contributes.sidebars[0].icon"},
		{name: "sidebar entry not listed", old: "entry: ui/index.html#changes", replacement: "entry: ui/none.html#changes", key: "contributes.sidebars[0].entry"},
		{name: "sidebar repeated", old: "sidebars: [{ id: changes, title: Changes, icon: git-diff, entry: ui/index.html#changes }]", replacement: "sidebars: [{ id: changes, title: C, icon: x, entry: ui/index.html#changes }, { id: changes, title: D, icon: x, entry: ui/index.html#changes }]", key: "contributes.sidebars"},
	})
}

func TestValidateReferences(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "rename names no action", old: "rename: git.rename,", replacement: "rename: git.nothing,", key: "contributes.folders.rename"},
		{name: "icon names no action", old: "icon: git.change-icon,", replacement: "icon: git.nothing,", key: "contributes.folders.icon"},
		{name: "remove names no action", old: "remove: git.remove }", replacement: "remove: git.nothing }", key: "contributes.folders.remove"},
		{name: "on close names no action", old: "on-close: git.discard-done", replacement: "on-close: git.nothing", key: "contributes.actions[2].opens.on-close"},
		{name: "attachment opens no action", old: "views:    []", replacement: `views:    []
  attachment-types: [{ id: a, title: A, icon: x, mime: [image/png], open: git.nothing }]`, key: "contributes.attachment-types[0].open"},
		{name: "handler repeats an action", old: "handlers: [git.new-thread,", replacement: "handlers: [git.detach, git.new-thread,", key: "contributes.actions"},
		{name: "command repeats an action", old: "{ id: git.openReview,", replacement: "{ id: git.detach,", key: "contributes.actions"},
	})
}

func TestValidateSchedule(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "interval below one minute", old: "every: 1m, while", replacement: "every: 59s, while", key: "schedule[0].every"},
		{name: "interval not a duration", old: "every: 1m, while", replacement: "every: soon, while", key: "schedule[0].every"},
		{name: "unknown condition", old: "id: pr-sweep,    every: 5m, while: space-open", replacement: "id: pr-sweep,    every: 5m, while: always", key: "schedule[1].while"},
		{name: "entry id with space", old: "{ id: forge-poll,", replacement: `{ id: "forge poll",`, key: "schedule[0].id"},
		{name: "entry repeated", old: "{ id: pr-sweep,", replacement: "{ id: forge-poll,", key: "schedule"},
	})
}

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

func TestValidateTools(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "tool name with dash", old: "name: branch_out", replacement: "name: branch-out", key: "contributes.tools[0].name"},
		{name: "tool name too long", old: "name: branch_out", replacement: "name: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", key: "contributes.tools[0].name"},
		{name: "tool without description", old: `      description: "Reply to an existing review thread. Get thread ids from list_review_threads."`, replacement: `      description: ""`, key: "contributes.tools[3].description"},
		{name: "tool description over one kibibyte", old: `      description: "Reply to an existing review thread. Get thread ids from list_review_threads."`, replacement: `      description: "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"`, key: "contributes.tools[3].description"},
		{name: "tool schema outside tools", old: "schema: tools/branch_out.schema.json", replacement: "schema: events/review-changed.schema.json", key: "contributes.tools[0].schema"},
		{name: "tool schema not listed", old: "schema: tools/branch_out.schema.json", replacement: "schema: tools/missing.schema.json", key: "contributes.tools[0].schema"},
		{name: "tool repeated", old: "name: set_branch_name", replacement: "name: branch_out", key: "contributes.tools"},
	})
}

func TestValidateWorld(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "world of another name", old: "world: crowbar:extension/extension@1.1.0", replacement: "world: crowbar:other/extension@1.1.0", key: "world"},
		{name: "world without version", old: "world: crowbar:extension/extension@1.1.0", replacement: "world: crowbar:extension/extension", key: "world"},
		{name: "world older than supported", old: "world: crowbar:extension/extension@1.1.0", replacement: "world: crowbar:extension/extension@0.9.0", key: "world"},
		{name: "world of the contract before", old: "world: crowbar:extension/extension@1.1.0", replacement: "world: crowbar:extension/extension@1.0.0", key: "world"},
		{name: "wasm not listed", old: "wasm: extension.wasm", replacement: "wasm: other.wasm", key: "wasm"},
		{name: "ui without trailing slash", old: "ui: ui/", replacement: "ui: ui", key: "ui"},
		{name: "ui escaping the package", old: "ui: ui/", replacement: "ui: ../ui/", key: "ui"},
	})
}

func TestVersionRules(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "version with sign", old: "version: 1.0.0", replacement: "version: 1.+1.0", key: "version"},
		{name: "version with four parts", old: "version: 1.0.0", replacement: "version: 1.0.0.0", key: "version"},
		{name: "world version with three dots", old: "world: crowbar:extension/extension@1.1.0", replacement: "world: crowbar:extension/extension@1.1.0.0", key: "world"},
		{name: "world version with empty part", old: "world: crowbar:extension/extension@1.1.0", replacement: "world: crowbar:extension/extension@1..0", key: "world"},
	})
}

func TestWorld_Supported(t *testing.T) {
	parsed, err := manifest.Parse([]byte(gitManifest(t)))

	require.NoError(t, err)
	assert.Equal(t, manifest.WorldName+"@1.1.0", parsed.World)
	assert.Equal(t, manifest.SupportedManifest, parsed.Manifest)
}

func editedWorkflow(
	t *testing.T,
	old string,
	replacement string,
) []byte {
	t.Helper()
	base, err := os.ReadFile(workflowManifestPath)
	require.NoError(t, err)
	require.Contains(t, string(base), old)
	return []byte(strings.Replace(string(base), old, replacement, 1))
}

func TestValidate_RefusesEachMisuseByItsKey(t *testing.T) {
	const (
		tabs      = "contributes.ide-tabs"
		drawing   = "when: own-thread, fixed: true, narrow: below }"
		newAction = "{ new-thread: { flow: new-workflow } }"
		shown     = "show: [workflow.file,"
		share     = "page-share: 60"
		badge     = "badge: { icon: tree-structure, label: New workflow }"
		starting  = "instructions: flows/new.md, submit: workflow.start"
		fileIcon  = "title: workflow.yaml, icon: ui/icons/file.svg, when: [folder, own-thread]"
	)
	tests := []rejection{
		{name: "the manifest before", old: "manifest: 2", replacement: "manifest: 1", key: "manifest"},
		{name: "no manifest version", old: "manifest: 2\n", replacement: "", key: "manifest"},
		{name: "flows without the grant", old: "  - instructions\n", replacement: "", key: "contributes.flows"},
		{name: "flow without an id", old: "{ id: change-workflow,", replacement: "{", key: "contributes.flows[1].id"},
		{name: "flow declared twice", old: "id: change-workflow", replacement: "id: new-workflow", key: "contributes.flows"},
		{name: "flow without a question", old: `question: "What should change?", `, replacement: "", key: "contributes.flows[1].question"},
		{name: "flow without instructions", old: ", instructions: flows/change.md", replacement: "", key: "contributes.flows[1].instructions"},
		{name: "instructions outside the package", old: "instructions: flows/change.md", replacement: "instructions: flows/gone.md", key: "contributes.flows[1].instructions"},
		{name: "badge without a label", old: badge, replacement: "badge: { icon: tree-structure }", key: "contributes.flows[0].badge.label"},
		{name: "badge without an icon", old: badge, replacement: "badge: { label: New }", key: "contributes.flows[0].badge.icon"},
		{name: "badge drawing not packed", old: badge, replacement: "badge: { icon: ui/gone.svg, label: New }", key: "contributes.flows[0].badge.icon"},
		{name: "submit nobody declares", old: starting, replacement: "instructions: flows/new.md, submit: workflow.gone", key: "contributes.flows[0].submit"},
		{name: "unknown key of a flow", old: starting, replacement: starting + ", model: big", key: "model"},
		{name: "when of no such kind", old: fileIcon, replacement: "title: workflow.yaml, when: [folder, galaxy]", key: "contributes.commands[0].when"},
		{name: "when named twice", old: fileIcon, replacement: "title: workflow.yaml, when: [folder, folder]", key: "contributes.commands[0].when"},
		{name: "when left empty", old: fileIcon, replacement: "title: workflow.yaml, when: []", key: "contributes.commands[0].when"},
		{name: "a tab in a Space", old: drawing, replacement: "when: space }", key: tabs + "[0].when"},
		{name: "command drawing not packed", old: fileIcon, replacement: "title: workflow.yaml, icon: ui/gone.svg, when: folder", key: "contributes.commands[0].icon"},
		{name: "tab drawing not packed", old: "icon: ui/icons/step.svg", replacement: "icon: ui/gone.svg", key: tabs + "[1].icon"},
		{name: "fixed outside own threads", old: drawing, replacement: "when: [folder, own-thread], fixed: true }", key: tabs + "[0].fixed"},
		{name: "two fixed tabs", old: "title: Step,     icon: ui/icons/step.svg,     entry: \"ui/index.html#step\",     when: [folder, own-thread]", replacement: "title: Step, icon: star, entry: \"ui/index.html#step\", when: own-thread, fixed: true", key: tabs},
		{name: "a tab narrow another way", old: drawing, replacement: "when: own-thread, narrow: above }", key: tabs + "[0].narrow"},
		{name: "page share of nothing", old: share, replacement: "page-share: 0", key: "contributes.views[0].page-share"},
		{name: "page share of everything", old: share, replacement: "page-share: 100", key: "contributes.views[0].page-share"},
		{name: "a view narrow another way", old: share + ", narrow: below", replacement: share + ", narrow: aside", key: "contributes.views[0].narrow"},
		{name: "shortcuts without when", old: "- { when: [folder, own-thread], show:", replacement: "- { show:", key: "contributes.shortcuts[0].when"},
		{name: "shortcuts in a Space", old: "- { when: [folder, own-thread], show:", replacement: "- { when: space, show:", key: "contributes.shortcuts[0].when"},
		{name: "shortcuts showing nothing", old: "show: [workflow.file, workflow.log, workflow.settings, tabs.openFile, tabs.newTerminal]", replacement: "show: []", key: "contributes.shortcuts[0].show"},
		{name: "shortcut to nobody's command", old: shown, replacement: "show: [workflow.gone,", key: "contributes.shortcuts[0].show"},
		{name: "shortcut twice", old: shown, replacement: "show: [tabs.openFile,", key: "contributes.shortcuts[0].show"},
		{name: "new-thread button with a placement", old: "surface: new-thread,", replacement: "surface: new-thread, placement: menu,", key: "contributes.actions[0].placement"},
		{name: "new-thread button without an icon", old: "surface: new-thread, icon: tree-structure,", replacement: "surface: new-thread,", key: "contributes.actions[0].icon"},
		{name: "two new-thread buttons", old: "{ id: workflow.empty,  surface: space, placement: menu,", replacement: "{ id: workflow.empty, surface: new-thread, icon: star,", key: "contributes.actions"},
		{name: "new thread with mode and flow", old: newAction, replacement: "{ new-thread: { mode: new, flow: new-workflow } }", key: "contributes.actions[0].opens.new-thread"},
		{name: "new thread with neither", old: newAction, replacement: "{ new-thread: {} }", key: "contributes.actions[0].opens.new-thread"},
		{name: "new thread with a flow nobody declares", old: newAction, replacement: "{ new-thread: { flow: gone } }", key: "contributes.actions[0].opens.new-thread.flow"},
		{name: "an action opening a command of Crowbar", old: newAction, replacement: "{ command: tabs.openFile }", key: "contributes.actions[0].opens.command"},
		{name: "a command of Crowbar that is none", old: "opens: { ide-tab: log }", replacement: "opens: { command: tabs.closeAll }", key: "contributes.commands[1].opens.command"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := manifest.Parse(editedWorkflow(t, tc.old, tc.replacement))

			var bad manifest.BadPackage
			require.ErrorAs(t, err, &bad)
			assert.Equal(t, tc.key, bad.Key)
		})
	}
}

func TestValidate_AcceptsACommandOfCrowbar(t *testing.T) {
	parsed, err := manifest.Parse(editedWorkflow(t, "opens: { ide-tab: log }", "opens: { command: tabs.newTerminal }"))

	require.NoError(t, err)
	assert.Equal(t, "tabs.newTerminal", parsed.Contributes.Commands[1].Opens.Command)
}
