package contribution_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

const (
	gitID   = extension.ID("git")
	fixture = "../manifest/testdata/git.yaml"
	views   = "views:    []"
)

var errMissing = errors.New("missing")

type edit struct {
	old         string
	replacement string
}

type pack struct {
	manifest []byte
	missing  string
	files    map[string][]byte
	err      error
}

func (p pack) Manifest(
	extension.ID,
) (
	[]byte,
	error,
) {
	return p.manifest, p.err
}

func (p pack) File(
	_ extension.ID,
	name string,
) (
	[]byte,
	error,
) {
	if name == p.missing {
		return nil, errMissing
	}
	if body, held := p.files[name]; held {
		return body, nil
	}
	return []byte("schema:" + name), nil
}

func manifestWith(
	t *testing.T,
	edits ...edit,
) []byte {
	t.Helper()
	raw, err := os.ReadFile(fixture)
	require.NoError(t, err)
	text := string(raw)
	for _, change := range edits {
		require.Contains(t, text, change.old)
		text = strings.Replace(text, change.old, change.replacement, 1)
	}
	return []byte(text)
}

func read(
	t *testing.T,
	edits ...edit,
) (
	contribution.Offer,
	grant.Ask,
) {
	t.Helper()
	got, ask, _, err := contribution.NewReader(pack{manifest: manifestWith(t, edits...)}).Read(unpack.Result{ID: gitID})
	require.NoError(t, err)
	return got, ask
}

func TestRead(t *testing.T) {
	reader := contribution.NewReader(pack{manifest: manifestWith(t)})

	got, _, storage, err := reader.Read(unpack.Result{ID: gitID})

	require.NoError(t, err)
	assert.Equal(t, gitID, got.ID)
	assert.Equal(t, "git", got.Entry.ID)
	assert.Equal(t, "Git", got.Entry.Name)
	assert.Equal(t, "Crowbar", got.Entry.Author)
	assert.Equal(t, 1, storage)
	assert.Empty(t, got.Provides)
	assert.Empty(t, got.Uses)
}

func TestRead_Refuses(t *testing.T) {
	tests := []struct {
		name string
		pack pack
		want error
	}{
		{name: "manifest unreadable", pack: pack{err: errMissing}, want: errMissing},
		{name: "tool schema missing", pack: pack{manifest: manifestWith(t), missing: "tools/branch_out.schema.json"}, want: errMissing},
		{name: "event schema missing", pack: pack{manifest: manifestWith(t), missing: "events/review-changed.schema.json"}, want: errMissing},
		{name: "manifest rejected", pack: pack{manifest: []byte("manifest: 2\n")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, _, err := contribution.NewReader(tt.pack).Read(unpack.Result{ID: gitID})

			require.Error(t, err)
			assert.Equal(t, tt.want != nil, errors.Is(err, tt.want))
		})
	}
}

func TestAsk_Capabilities(t *testing.T) {
	tests := []struct {
		name  string
		edits []edit
		want  []grant.Capability
	}{
		{
			name: "as declared",
			want: []grant.Capability{
				grant.Process("gh"), grant.Process("git"), grant.Process("glab"),
				grant.Net("avatars.githubusercontent.com"),
				grant.FSReadWrite, grant.AgentsStart, grant.MCP,
			},
		},
		{
			name: "read access and secret",
			edits: []edit{
				{old: "  - fs: read-write\n", replacement: "  - fs: read\n  - secret\n"},
				{old: "  - agents: start\n", replacement: ""},
				{old: "  - mcp\n", replacement: ""},
			},
			want: []grant.Capability{
				grant.Process("gh"), grant.Process("git"), grant.Process("glab"),
				grant.Net("avatars.githubusercontent.com"),
				grant.FSRead, grant.Secret,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, ask := read(t, tt.edits...)

			assert.Equal(t, tt.want, ask.Capabilities)
		})
	}
}

func TestAsk_Templates(t *testing.T) {
	got, ask := read(t)

	want := grant.Template{
		Program:     "git",
		DenyArgs:    []string{"-c", "--upload-pack", "--receive-pack", "--exec", "--config-env"},
		AllowConfig: []string{"core.quotePath=false"},
		Env:         []string{"GIT_OPTIONAL_LOCKS"},
	}
	require.Len(t, ask.Templates, 3)
	assert.Equal(t, want, ask.Templates["git"])
	assert.Equal(t, ask.Templates, got.Templates)
	assert.Equal(t, "gh", ask.Templates["gh"].Program)
}

func TestAsk_Tools(t *testing.T) {
	_, ask := read(t)

	require.Len(t, ask.Tools, 8)
	assert.Equal(t, "branch_out", ask.Tools[0].Name)
	assert.Equal(t, "schema:tools/branch_out.schema.json", ask.Tools[0].Schema)
}

func actionByID(
	t *testing.T,
	id string,
) contribution.Action {
	t.Helper()
	got, _ := read(t)
	for _, item := range got.Entry.Contributions.Actions {
		if item.ID == id {
			return item
		}
	}
	require.Failf(t, "action not found", "%s", id)
	return contribution.Action{}
}

func TestAction_Confirm(t *testing.T) {
	got := actionByID(t, "git.detach")

	assert.Equal(t, "row", got.Surface)
	assert.Equal(t, "hover", got.Placement)
	assert.Equal(t, "link-break", got.Icon)
	assert.Equal(t, "stated", got.On)
	require.NotNil(t, got.Confirm)
	assert.Equal(t, "Detach to manage {branch}", got.Confirm.Title)
	assert.Equal(t, "Detach", got.Confirm.ConfirmLabel)
	assert.False(t, got.Confirm.Destructive)
	assert.Nil(t, got.Input)
	assert.Nil(t, got.Opens)
}

func TestAction_DirectoryInput(t *testing.T) {
	got := actionByID(t, "git.add-repo")

	assert.Equal(t, &contribution.DirectoryInput{Title: "Add repository", Submit: "Add repository"}, got.Input)
	assert.Equal(t, "before:new-folder", got.Order)
	assert.Equal(t, "space", got.Surface)
}

func TestAction_Flags(t *testing.T) {
	assert.True(t, actionByID(t, "git.retry").Retry)
	assert.True(t, actionByID(t, "git.discard").Hold)
	assert.False(t, actionByID(t, "git.lock").Hold)
}

func TestAttachmentsAndRenderers(t *testing.T) {
	got, _ := read(t, edit{old: views, replacement: views + `
  attachment-types: [{ id: image, title: Image, icon: image, mime: [image/png, image/jpeg], open: git.status }]
  block-renderers: [{ lang: diff, entry: ui/index.html#diff }]`})
	declared := got.Entry.Contributions

	assert.Equal(t, []contribution.AttachmentType{{
		ID: "image", Title: "Image", Icon: "image", Mime: []string{"image/png", "image/jpeg"}, Open: "git.status",
	}}, declared.AttachmentTypes)
	assert.Equal(t, []contribution.BlockRenderer{{Lang: "diff", Entry: "ui/index.html#diff"}}, declared.BlockRenderers)
}

func TestCommands(t *testing.T) {
	got, _ := read(t)

	commands := got.Entry.Contributions.Commands
	require.Len(t, commands, 2)
	assert.Equal(t, "git.showChanges", commands[1].ID)
	assert.Equal(t, "Show changes", commands[1].Title)
	assert.Equal(t, []string{"space"}, commands[1].When)
	assert.Equal(t, "mod+3", commands[1].Keybinding)
}

func TestConvertedListsKeepManifestOrder(t *testing.T) {
	got, _ := read(t)

	actions := got.Entry.Contributions.Actions
	require.Len(t, actions, 9)
	assert.Equal(t, "git.detach", actions[0].ID)
	assert.Equal(t, "git.add-repo", actions[8].ID)
}

func TestEmptyListsStayNil(t *testing.T) {
	got, _ := read(t)

	assert.Nil(t, got.Entry.Contributions.Views)
	assert.Nil(t, got.Entry.Contributions.AttachmentTypes)
	assert.Nil(t, got.Provides)
	assert.Nil(t, got.Uses)
}

func TestEmits(t *testing.T) {
	got, _ := read(t)

	assert.Equal(t, []contribution.Event{{
		Name:   "git.review-changed",
		Schema: []byte("schema:events/review-changed.schema.json"),
	}}, got.Emits)
}

func TestFolders(t *testing.T) {
	got, _ := read(t)

	assert.Equal(t, contribution.Folders{
		Owner:       true,
		Rename:      "git.rename",
		Icon:        "git.change-icon",
		IconSources: []contribution.IconSource{{ID: "forge", Label: "GitHub", Icon: "star"}},
		Remove:      "git.remove",
	}, got.Entry.Contributions.Folders)
}

const hostingDocument = `{
  "functions": [{"name": "pull-request-for", "input": {"type": "object"}, "result": {"type": "string"}}],
  "events": [{"name": "forge.pr-changed", "schema": {"type": "object"}}]
}`

func interopEdits() []edit {
	return []edit{
		{old: "files:\n", replacement: "files:\n  interfaces/hosting.json: 1d4f04c229539c7c0e8174fc7b0a1b90d2e58b620ea351c08780cb1eeca402da\n"},
		{old: "provides: []", replacement: "provides: [crowbar:forge/hosting@1.0.0]"},
		{old: "uses: []", replacement: "uses: [{ iface: crowbar:review/threads@2.1.0 }]"},
	}
}

func TestInterop(t *testing.T) {
	reader := contribution.NewReader(pack{
		manifest: manifestWith(t, interopEdits()...),
		files:    map[string][]byte{"interfaces/hosting.json": []byte(hostingDocument)},
	})

	got, ask, _, err := reader.Read(unpack.Result{ID: gitID})

	require.NoError(t, err)
	assert.Equal(t, []contribution.Interface{{
		Ref:       "crowbar:forge/hosting@1.0.0",
		Functions: []contribution.Function{{Name: "pull-request-for", Input: []byte(`{"type": "object"}`), Result: []byte(`{"type": "string"}`)}},
		Events:    []contribution.Event{{Name: "forge.pr-changed", Schema: []byte(`{"type": "object"}`)}},
	}}, got.Provides)
	assert.Equal(t, []string{"crowbar:review/threads@2.1.0"}, got.Uses)
	assert.Contains(t, ask.Capabilities, grant.Use("crowbar:review/threads"))
}

func TestInterop_Refuses(t *testing.T) {
	tests := []struct {
		name string
		pack pack
		ref  string
	}{
		{name: "interface file missing", pack: pack{manifest: manifestWith(t, interopEdits()...), missing: "interfaces/hosting.json"}, ref: "crowbar:forge/hosting@1.0.0"},
		{name: "interface file malformed", pack: pack{manifest: manifestWith(t, interopEdits()...), files: map[string][]byte{"interfaces/hosting.json": []byte("{not json")}}, ref: "crowbar:forge/hosting@1.0.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, _, err := contribution.NewReader(tt.pack).Read(unpack.Result{ID: gitID})

			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.ref)
		})
	}
}

func TestModals(t *testing.T) {
	got, _ := read(t)

	modals := got.Entry.Contributions.Modals
	require.Len(t, modals, 2)
	assert.Equal(t, "discard", modals[0].ID)
	assert.Equal(t, "Discard worktree", modals[0].Title)
	assert.Equal(t, "ui/index.html#discard", modals[0].Entry)
	assert.Equal(t, "small", modals[0].Size)
	assert.Equal(t, []string{"folder"}, modals[0].Params)
}

func TestOpens(t *testing.T) {
	got, _ := read(t)
	commands := got.Entry.Contributions.Commands

	assert.Equal(t, &contribution.Opens{
		Modal:   "discard",
		OnClose: "git.discard-done",
		When:    "work-at-risk",
	}, actionByID(t, "git.discard").Opens)
	assert.Equal(t, &contribution.Opens{
		NewThread: &contribution.NewThreadOpen{Mode: "import"},
	}, actionByID(t, "git.import").Opens)
	assert.Equal(t, &contribution.Opens{IDETab: "review"}, commands[0].Opens)
	assert.Equal(t, &contribution.Opens{Sidebar: "changes"}, commands[1].Opens)
}

func TestPages(t *testing.T) {
	got, _ := read(t, edit{old: views, replacement: "views:    [{ id: board, entry: ui/index.html#board, for: folder }]"})
	declared := got.Entry.Contributions

	assert.Equal(t, []contribution.IDETab{{
		ID: "review", Title: "Branch review", Icon: "git-pull-request", Entry: "ui/index.html#review", When: []string{"thread"},
	}}, declared.IDETabs)
	assert.Equal(t, []contribution.Sidebar{{
		ID: "changes", Title: "Changes", Icon: "git-diff", Entry: "ui/index.html#changes",
	}}, declared.Sidebars)
	assert.Equal(t, []contribution.View{{ID: "board", Entry: "ui/index.html#board", For: "folder"}}, declared.Views)
}

func TestSchedule(t *testing.T) {
	got, _ := read(t)

	schedule := got.Entry.Contributions.Schedule
	require.Len(t, schedule, 3)
	assert.Equal(t, contribution.ScheduleEntry{ID: "forge-poll", Every: "1m", While: "thread-open"}, schedule[0])
}

func TestSet_NamedLists(t *testing.T) {
	got, _ := read(t, edit{old: views, replacement: views + "\n  settings-page: ui/index.html#settings"})
	declared := got.Entry.Contributions

	assert.Equal(t, []string{"row.subtitle", "row.badges", "thread-header.chips", "thread.notices"}, declared.Decorations)
	assert.Len(t, declared.Handlers, 28)
	assert.Equal(t, []string{"new-thread.footer"}, declared.Slots)
	assert.Equal(t, []string{"move", "file-write"}, declared.Constraints)
	assert.Equal(t, "ui/index.html#settings", declared.SettingsPage)
}

func TestSet_Events(t *testing.T) {
	got, _ := read(t)

	assert.Equal(t, contribution.Events{
		Subscribe:   []string{"space.opened", "folder.deleted", "thread.created", "thread.opened", "thread.changed", "thread.moved", "fs.changed"},
		WatchIgnore: []string{".git/objects/**", ".git/logs/**"},
		Emit:        []string{"git.review-changed"},
	}, got.Entry.Contributions.Events)
}

func TestSettings(t *testing.T) {
	got, _ := read(t)

	settings := got.Entry.Contributions.Settings
	require.Len(t, settings, 2)
	assert.Equal(t, contribution.Setting{
		Key:         "git.showGitStatusInFileTree",
		Section:     "File Tree",
		Title:       "Show Git Status In File Tree",
		Description: "Display Git color decorations in Files",
		Type:        "boolean",
		Default:     true,
		Scope:       "global",
	}, settings[1])
}

func TestTools_Contributed(t *testing.T) {
	got, _ := read(t)

	tools := got.Entry.Contributions.Tools
	require.Len(t, tools, 8)
	assert.Equal(t, contribution.Tool{
		Name:        "set_branch_name",
		Description: "Rename this workspace's branch. Call once the task is achieved — the branch name should describe what shipped, not what was asked.",
		Schema:      "tools/set_branch_name.schema.json",
	}, tools[1])
	assert.True(t, tools[5].ReadOnly)
}

func TestTools_SourcesCarrySchemaBytes(t *testing.T) {
	got, _ := read(t)

	require.Len(t, got.Tools, 8)
	assert.Equal(t, "branch_out", got.Tools[0].Name)
	assert.Equal(t, "schema:tools/branch_out.schema.json", string(got.Tools[0].Schema))
	assert.False(t, got.Tools[0].ReadOnly)
	assert.True(t, got.Tools[5].ReadOnly)
}
