package enabled_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/enabled"
)

func asEnabled(
	_ string,
	_ string,
) int {
	return 0
}

func enabling(
	t *testing.T,
	entries ...contribution.Entry,
) enabled.Contributions {
	t.Helper()
	catalog := contribution.NewCatalog(asEnabled)
	for _, entry := range entries {
		require.NoError(t, catalog.Enable(entry))
	}
	return enabled.New(catalog)
}

func TestContributionsSubscribing(t *testing.T) {
	catalog := contribution.NewCatalog(asEnabled)
	held := enabled.New(catalog)
	tests := []struct {
		name string
		step func(t *testing.T)
		want []domainextension.ID
	}{
		{"empty catalog", func(*testing.T) {}, nil},
		{"two enabled", func(t *testing.T) {
			t.Helper()
			require.NoError(t, catalog.Enable(contribution.Entry{ID: "alpha"}))
			require.NoError(t, catalog.Enable(contribution.Entry{ID: "beta"}))
		}, []domainextension.ID{"alpha", "beta"}},
		{"one disabled", func(*testing.T) { catalog.Disable("alpha") }, []domainextension.ID{"beta"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.step(t)

			requireSubscribing(t, held.Subscribing(), tt.want)
		})
	}
}

func requireSubscribing(
	t *testing.T,
	got []domainextension.ID,
	want []domainextension.ID,
) {
	t.Helper()
	if want == nil {
		assert.Empty(t, got)
		return
	}
	assert.Equal(t, want, got)
}

func owner() contribution.Entry {
	return contribution.Entry{ID: "alpha", Contributions: contribution.Set{
		Folders: contribution.Folders{Owner: true, Rename: "alpha.rename", Icon: "alpha.change-icon"},
		Actions: []contribution.Action{
			{ID: "alpha.retry", Surface: "row", Placement: "menu", Label: "Retry", On: "always", Retry: true},
			{ID: "alpha.discard", Surface: "row", Placement: "menu", Label: "Discard", On: "always", Hold: true, Opens: &contribution.Opens{Modal: "discard", OnClose: "alpha.discard-done"}},
			{ID: "alpha.detach", Surface: "row", Placement: "menu", Label: "Detach", On: "always"},
			{ID: "alpha.move", Surface: "row", Placement: "menu", Label: "Move", On: "thread", Opens: &contribution.Opens{Modal: "discard", OnClose: "alpha.move-done"}},
		},
		Handlers: []string{"alpha.discard-done", "alpha.move-done", "alpha.rename", "alpha.change-icon"},
		Modals:   []contribution.Modal{{ID: "discard", Title: "Discard", Entry: "discard.html", Size: "small"}},
	}}
}

type testFolderActionsCase struct {
	name     string
	disabled bool
	id       domainextension.ID
	rename   string
	retry    string
	declared bool
}

func TestFolderActions(t *testing.T) {
	tests := []testFolderActionsCase{
		{"the actions an enabled owner declares", false, "alpha", "alpha.rename", "alpha.retry", true},
		{"a disabled owner", true, "alpha", "", "", false},
		{"an unknown owner", false, "other", "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testFolderActionsCase) run(
	t *testing.T,
) {
	var entries []contribution.Entry
	if !tt.disabled {
		entries = append(entries, owner())
	}
	held := enabling(t, entries...)

	rename, renames := held.RenameAction(tt.id)
	retry, retries := held.RetryAction(tt.id)

	assert.Equal(t, []string{tt.rename, tt.retry}, []string{rename, retry})
	assert.Equal(t, []bool{tt.declared, tt.declared}, []bool{renames, retries})
}

type testHeldActionCase struct {
	name     string
	disabled bool
	owner    domainextension.ID
	action   string
	want     bool
}

func TestHeldAction(t *testing.T) {
	tests := []testHeldActionCase{
		{"a hold action", false, "alpha", "alpha.discard", true},
		{"the on-close action of an opening action", false, "alpha", "alpha.discard-done", true},
		{"the on-close action of an item that does not hold its row", false, "alpha", "alpha.move-done", false},
		{"a plain action", false, "alpha", "alpha.detach", false},
		{"an unknown action", false, "alpha", "alpha.nothing", false},
		{"a disabled extension", true, "alpha", "alpha.discard", false},
		{"an unknown owner", false, "other", "alpha.discard", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testHeldActionCase) run(
	t *testing.T,
) {
	var entries []contribution.Entry
	if !tt.disabled {
		entries = append(entries, owner())
	}

	assert.Equal(t, tt.want, enabling(t, entries...).HeldAction(tt.owner, tt.action))
}

func slotted(
	id string,
	slots ...string,
) contribution.Entry {
	return contribution.Entry{ID: id, Contributions: contribution.Set{Slots: slots}}
}

func TestFootersListsEnabledExtensionsDeclaringTheSlotInEnableOrder(t *testing.T) {
	tests := []struct {
		name    string
		entries []contribution.Entry
		want    []domainextension.ID
	}{
		{"in enable order", []contribution.Entry{slotted("beta", "new-thread.footer"), slotted("alpha", "new-thread.footer")}, []domainextension.ID{"beta", "alpha"}},
		{"an extension without the slot", []contribution.Entry{slotted("alpha"), slotted("beta", "new-thread.footer")}, []domainextension.ID{"beta"}},
		{"nothing enabled", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := enabling(t, tt.entries...).Footers(context.Background())

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestDeclaresFooter(t *testing.T) {
	tests := []struct {
		name      string
		entries   []contribution.Entry
		extension domainextension.ID
		want      bool
	}{
		{"an enabled extension declaring the slot", []contribution.Entry{slotted("alpha", "new-thread.footer")}, "alpha", true},
		{"an enabled extension without the slot", []contribution.Entry{slotted("alpha")}, "alpha", false},
		{"a disabled extension", nil, "alpha", false},
		{"an unknown extension", []contribution.Entry{slotted("alpha", "new-thread.footer")}, "ghost", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := enabling(t, tt.entries...).DeclaresFooter(context.Background(), tt.extension)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestDeclaresSubmit(t *testing.T) {
	entry := contribution.Entry{ID: "alpha", Contributions: contribution.Set{
		Actions:  []contribution.Action{{ID: "alpha.submit", Surface: "row", Placement: "menu", Label: "Submit", On: "always"}},
		Handlers: []string{"alpha.handler"},
		Commands: []contribution.Command{{ID: "alpha.command", Title: "Command", When: "space"}},
	}}
	tests := []struct {
		name      string
		listed    int
		extension domainextension.ID
		submit    string
		want      bool
	}{
		{"an action id", 1, "alpha", "alpha.submit", true},
		{"a handler id", 1, "alpha", "alpha.handler", true},
		{"a command id", 1, "alpha", "alpha.command", true},
		{"an undeclared id", 1, "alpha", "alpha.other", false},
		{"a disabled extension", 0, "alpha", "alpha.submit", false},
		{"an unknown extension", 1, "ghost", "alpha.submit", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entries := []contribution.Entry{entry}[:tt.listed]

			got, err := enabling(t, entries...).DeclaresSubmit(context.Background(), tt.extension, tt.submit)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func subscriber() contribution.Entry {
	return contribution.Entry{ID: "alpha", Contributions: contribution.Set{
		Events: contribution.Events{Subscribe: []string{event.ThreadCreated.String(), event.FsChanged.String()}},
	}}
}

type testSubscribesCase struct {
	name     string
	disabled bool
	id       domainextension.ID
	event    event.Name
	want     bool
}

func TestSubscribes(t *testing.T) {
	tests := []testSubscribesCase{
		{"an event the manifest subscribes to", false, "alpha", event.ThreadCreated, true},
		{"a signal the manifest subscribes to", false, "alpha", event.FsChanged, true},
		{"an event delivered without a subscription", false, "alpha", event.PermissionGranted, true},
		{"an event it never subscribed to", false, "alpha", event.ThreadDeleted, false},
		{"a disabled extension", true, "alpha", event.ThreadCreated, false},
		{"an unknown extension", false, "other", event.ThreadCreated, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testSubscribesCase) run(
	t *testing.T,
) {
	var entries []contribution.Entry
	if !tt.disabled {
		entries = append(entries, subscriber())
	}

	got, err := enabling(t, entries...).Subscribes(context.Background(), tt.id, tt.event)

	require.NoError(t, err)
	assert.Equal(t, tt.want, got)
}

func TestSubscribingIsTheEnabledExtensions(t *testing.T) {
	held := enabling(t, subscriber())

	assert.Equal(t, []domainextension.ID{"alpha"}, held.Subscribing())
}

func TestWatchIgnore(t *testing.T) {
	watcher := contribution.Entry{ID: "alpha", Contributions: contribution.Set{
		Events: contribution.Events{Subscribe: []string{event.FsChanged.String()}, WatchIgnore: []string{".git/objects/**", ".git/logs/**"}},
	}}
	quiet := contribution.Entry{ID: "quiet", Contributions: contribution.Set{
		Events: contribution.Events{WatchIgnore: []string{"tmp/**"}},
	}}
	tests := []struct {
		name       string
		owner      string
		globs      []string
		subscribed bool
	}{
		{"an owner subscribed to fs.changed", "alpha", []string{".git/objects/**", ".git/logs/**"}, true},
		{"an owner not subscribed to fs.changed", "quiet", []string{"tmp/**"}, false},
		{"an unknown owner", "other", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			globs, subscribed := enabling(t, watcher, quiet).WatchIgnore(tt.owner)

			assert.Equal(t, tt.globs, globs)
			assert.Equal(t, tt.subscribed, subscribed)
		})
	}
}
