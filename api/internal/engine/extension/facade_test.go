package extension_test

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/ext"
	"github.com/char2cs/crowbar/api/internal/api/route/system/catalogue"
	"github.com/char2cs/crowbar/api/internal/app/access/document"
	"github.com/char2cs/crowbar/api/internal/app/access/file"
	"github.com/char2cs/crowbar/api/internal/app/access/search"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var _ newthread.PullFooters = (*extension.Footers)(nil)

func TestFootersFooter(t *testing.T) {
	branch := "main"
	footer := runtime.SlotItemFooter{Value: runtime.Footer{
		Submit: "demo.new-thread",
		Fields: []runtime.Field{{Id: "branch", Default: &branch}, {Id: "name"}},
	}}
	tests := []struct {
		name  string
		items []runtime.SlotItem
		want  domain.PullAnswer
	}{
		{
			name:  "a footer carries its submit action and field defaults",
			items: []runtime.SlotItem{footer},
			want: domain.PullAnswer{
				Submit: "demo.new-thread",
				Fields: []domain.PullField{{ID: "branch", Default: &branch}, {ID: "name"}},
			},
		},
		{name: "no footer item answers nothing", items: nil, want: domain.PullAnswer{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.guest.items = tt.items

			got, err := extension.NewFooters(extension.NewSlotCaller(r.ext)).Footer(t.Context(), domain.PullInput{Ext: demoID, Space: spaceOne, Folder: "folder-1"})

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			calls := r.guest.called("slot")
			require.Len(t, calls, 1)
			assert.Equal(t, "new-thread.footer", calls[0].args[0])
			assert.Contains(t, fmt.Sprintf("%+v", calls[0].args[1]), "F0:mode F1:new")
		})
	}
}

var _ slot.Caller = (*extension.SlotCaller)(nil)

type slotCallerCase struct {
	name string
	call domain.SlotCall
	want []string
}

func TestSlotCallerSlot(t *testing.T) {
	tests := []slotCallerCase{
		{
			name: "an import call in an owned folder",
			call: domain.SlotCall{Space: spaceOne, Folder: "folder-1", OwnerKey: "worktree-a", Mode: domain.SlotModeImport},
			want: []string{"SpaceId:space-1", "SpaceRoot:/spaces/one", "F0:mode F1:import", "Origin:{Value:slot}"},
		},
		{
			name: "a new call at space level",
			call: domain.SlotCall{Space: spaceTwo, Mode: domain.SlotModeNew},
			want: []string{"SpaceId:space-2", "SpaceRoot:/spaces/two", "F0:mode F1:new", "FolderKey:<nil>"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c slotCallerCase) check(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)

	items, err := extension.NewSlotCaller(r.ext).Slot(t.Context(), demoID, "new-thread.footer", c.call)

	require.NoError(t, err)
	assert.Empty(t, items)
	calls := r.guest.called("slot")
	require.Len(t, calls, 1)
	assert.Equal(t, "new-thread.footer", calls[0].args[0])
	for _, fragment := range c.want {
		assert.Contains(t, fmt.Sprintf("%+v", calls[0].args[1]), fragment)
	}
}

var _ newthread.SubmitExtensions = (*extension.Submits)(nil)

func TestSubmitsSubmit(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  domain.SubmitResult
	}{
		{name: "a returned folder is the result", value: `{"folder":"worktree-a"}`, want: domain.SubmitResult{Folder: "worktree-a"}},
		{name: "an empty answer returns no folder", value: " ", want: domain.SubmitResult{}},
		{name: "an answer without a folder returns none", value: `{}`, want: domain.SubmitResult{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.guest.value = tt.value

			got, err := extension.NewSubmits(r.ext).Submit(t.Context(), domain.SubmitCall{
				Ext:       demoID,
				Submit:    "demo.new-thread",
				Values:    []byte(`{"branch":"x"}`),
				Space:     spaceOne,
				Folder:    "folder-1",
				OwnerKey:  "repo:/work",
				Thread:    "thread-1",
				Key:       "key-1",
				Operation: "op-1",
			})

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			calls := r.guest.called("action")
			require.Len(t, calls, 1)
			assert.Equal(t, "demo.new-thread", calls[0].args[0])
			assert.JSONEq(t, `{"branch":"x"}`, fmt.Sprint(calls[0].args[2]))
			built, isContext := calls[0].args[1].(runtime.Context)
			require.True(t, isContext)
			assert.Equal(t, runtime.OriginUser{}, built.Origin)
			assert.Equal(t, "folder-1", *built.FolderId)
			assert.Equal(t, "repo:/work", *built.FolderKey)
			assert.Equal(t, "thread-1", *built.ThreadId)
			assert.Equal(t, "thread-1", *built.PendingThreadId)
			assert.Equal(t, "key-1", *built.IdempotencyKey)
		})
	}
}

func TestSubmitsSubmit_Refuses(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		failure error
	}{
		{name: "a guest failure", value: "{}", failure: errors.New("guest failed")},
		{name: "an answer that is not json", value: "done"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.guest.value = tt.value
			r.guest.failure = tt.failure

			_, err := extension.NewSubmits(r.ext).Submit(t.Context(), domain.SubmitCall{Ext: demoID, Submit: "demo.new-thread", Space: spaceOne})

			require.Error(t, err)
		})
	}
}

var _ newthread.RetryExtensions = (*extension.Retries)(nil)

func TestRetriesSubmit(t *testing.T) {
	tests := []struct {
		name    string
		consent operation.DeleteConsent
		want    runtime.DeleteConsent
	}{
		{name: "keeping work at risk", consent: operation.KeepWorkAtRisk, want: runtime.DeleteConsentKeepWorkAtRisk},
		{name: "discarding work at risk", consent: operation.DiscardWorkAtRisk, want: runtime.DeleteConsentDiscardWorkAtRisk},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.guest.value = `{"folder":"worktree-a"}`

			got, err := extension.NewRetries(r.ext).Submit(t.Context(), operation.RetryCall{
				Ext:        demoID,
				Submit:     "demo.new-thread",
				Values:     []byte(`{}`),
				Space:      spaceOne,
				Folder:     "folder-1",
				Thread:     "thread-1",
				RetryOf:    "worktree-a",
				RetryState: []byte(`{"sha":"abc"}`),
				Key:        "attempt-2",
				Operation:  "op-1",
				Origin:     domain.UserOrigin(),
				Consent:    tt.consent,
			})

			require.NoError(t, err)
			assert.Equal(t, domain.SubmitResult{Folder: "worktree-a"}, got)
			calls := r.guest.called("action")
			require.Len(t, calls, 1)
			built, isContext := calls[0].args[1].(runtime.Context)
			require.True(t, isContext)
			assert.Equal(t, "worktree-a", *built.RetryOf)
			assert.JSONEq(t, `{"sha":"abc"}`, *built.RetryState)
			assert.Equal(t, "attempt-2", *built.IdempotencyKey)
			assert.Equal(t, tt.want, *built.Consent)
			assert.Equal(t, "thread-1", *built.ThreadId)
			assert.Nil(t, built.PendingThreadId)
		})
	}
}

func TestRetriesSubmit_RefusesAGuestFailure(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.guest.failure = errors.New("guest failed")

	_, err := extension.NewRetries(r.ext).Submit(t.Context(), operation.RetryCall{Ext: demoID, Submit: "demo.new-thread", Space: spaceOne, Origin: domain.UserOrigin()})

	require.Error(t, err)
}

var _ structure.SpaceExtensions = (*extension.SpaceOwners)(nil)

type spaceOwnersCase struct {
	name string
	edit func(manifest string) string
	want []folder.SpaceOwner
}

func TestSpaceOwnersOwners(t *testing.T) {
	tests := []spaceOwnersCase{
		{name: "an owner that declares a remove", edit: owning, want: []folder.SpaceOwner{{ID: demoID, Name: "Demo", Enabled: true, Removes: true}}},
		{name: "an extension that owns no folder", edit: identity},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c spaceOwnersCase) check(t *testing.T) {
	r := newRig(t)
	r.turnOnEdited(t, c.edit)

	assert.Equal(t, c.want, extension.NewSpaceOwners(r.ext).Owners())
}

type removeCase struct {
	name    string
	edit    func(manifest string) string
	missing bool
}

func TestSpaceOwnersRemove(t *testing.T) {
	tests := []removeCase{
		{name: "an owner that declares a remove", edit: owning},
		{name: "an extension that declares none", edit: identity, missing: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c removeCase) check(t *testing.T) {
	r := newRig(t)
	r.turnOnEdited(t, c.edit)
	removal := folder.SpaceRemoval{
		Owner:   demoID,
		Folder:  folder.Folder{ID: "folder-1", Space: spaceOne, OwnerKey: "repo"},
		Origin:  domain.UserOrigin(),
		Key:     "key/folder-1",
		Consent: operation.DiscardWorkAtRisk,
	}

	err := extension.NewSpaceOwners(r.ext).Remove(t.Context(), removal)

	calls := r.guest.called("action")
	if c.missing {
		require.ErrorIs(t, err, model.ErrNotFound)
		assert.Empty(t, calls)
		return
	}
	require.NoError(t, err)
	require.Len(t, calls, 1)
	assert.Equal(t, "demo.remove", calls[0].args[0])
	scope := fmt.Sprintf("%+v", calls[0].args[1])
	for _, fragment := range []string{"SpaceId:space-1", "SpaceRoot:/spaces/one", "FolderKey:", "IdempotencyKey:"} {
		assert.Contains(t, scope, fragment)
	}
}

func TestSpaceOwnersActRunsTheDeclaredActionWithTheStoredCall(t *testing.T) {
	r := newRig(t)
	r.turnOnEdited(t, owning)

	err := extension.NewSpaceOwners(r.ext).Act(t.Context(), folder.SpaceAction{
		Owner:     demoID,
		Folder:    folder.Folder{ID: "folder-1", Space: spaceOne, OwnerKey: "repo"},
		Action:    "demo.discard",
		Values:    `{"a":1}`,
		Origin:    domain.UserOrigin(),
		Key:       "key/folder-1",
		Consent:   operation.DiscardWorkAtRisk,
		Operation: "op-1",
		State:     []byte(`{"checked":true}`),
	})

	require.NoError(t, err)
	calls := r.guest.called("action")
	require.Len(t, calls, 1)
	assert.Equal(t, "demo.discard", calls[0].args[0])
	scope := reflect.ValueOf(calls[0].args[1])
	for field, want := range map[string]string{"FolderKey": "repo", "IdempotencyKey": "key/folder-1", "RetryState": `{"checked":true}`} {
		assert.Equal(t, want, reflect.Indirect(scope.FieldByName(field)).String(), field)
	}
}

var _ slot.Revisions = (*extension.Revisions)(nil)

func TestRevisionsAdvance(t *testing.T) {
	r := newRig(t)
	revisions := extension.NewRevisions(r.ext)

	first := revisions.Advance(spaceOne)
	second := revisions.Advance(spaceOne)
	other := revisions.Advance(spaceTwo)

	assert.Equal(t, uint64(1), first)
	assert.Equal(t, uint64(2), second)
	assert.Equal(t, uint64(1), other)
}

var (
	_ file.Constraints     = (*extension.FolderConstraints)(nil)
	_ search.Constraints   = (*extension.FolderConstraints)(nil)
	_ document.Constraints = (*extension.FolderConstraints)(nil)
)

func TestFolderConstraintsConstraints(t *testing.T) {
	stored := extension.ConstraintRecord{
		Extension: demoID.String(),
		Folders:   []byte(`{"folder-1":[{"on":"file-write","effect":"deny","reason":"locked"}]}`),
	}
	tests := []struct {
		name   string
		folder string
		want   []domain.ConstraintRule
	}{
		{"a folder with a stored rule", "folder-1", []domain.ConstraintRule{{On: "file-write", Effect: "deny", Reason: "locked"}}},
		{"a folder without rules", "folder-2", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			require.NoError(t, r.rules.Save(t.Context(), stored))

			got, err := extension.NewFolderConstraints(r.ext).Constraints(t.Context(), demoID.String(), tt.folder)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

var _ catalogue.Source = (*extension.CatalogueSource)(nil)

func TestCatalogueSourceCatalogue(t *testing.T) {
	provided := registry.Offer{ID: "forge", Provides: []registry.Interface{{
		Ref:       "forge:review@1.0.0",
		Functions: []registry.Function{{Name: "open"}, {Name: "close"}},
		Events:    []registry.Event{{Name: "opened", Schema: []byte(`{"type":"object"}`)}},
	}}}
	tests := []catalogueCase{
		{name: "nothing declared lists no interface", want: []domain.CatalogueInterfaceView{}},
		{
			name:  "a declared provider lists its functions and events",
			offer: &provided,
			want: []domain.CatalogueInterfaceView{{
				Interface: "forge:review",
				Version:   "1.0.0",
				Provider:  "forge",
				Functions: []string{"open", "close"},
				Events:    []domain.CatalogueEventView{{Name: "opened", Schema: []byte(`{"type":"object"}`)}},
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

type catalogueCase struct {
	name  string
	offer *registry.Offer
	want  []domain.CatalogueInterfaceView
}

func (c catalogueCase) check(t *testing.T) {
	r := newRig(t)
	if c.offer != nil {
		require.NoError(t, r.reg.Install(t.Context(), registry.Candidate{ID: c.offer.ID, Release: registry.Release{Version: "1.0.0", Digest: "d"}}))
		require.NoError(t, r.reg.Declare(*c.offer))
	}

	got := extension.NewCatalogueSource(r.ext).Catalogue()

	assert.Equal(t, c.want, got.Interfaces)
	assert.Equal(t, r.ext.Catalogue().Revision, got.Revision)
}

var _ ext.Statuses = (*extension.Statuses)(nil)

func TestStatusesMapTheEngineStatus(t *testing.T) {
	tests := []struct {
		name  string
		calls int
		want  domain.ExtensionStatus
	}{
		{"an extension that never ran", 0, domain.ExtensionStatus{CacheEntries: 3}},
		{"an extension that served calls", 2, domain.ExtensionStatus{Instances: 1, MemoryBytes: 4096, Calls: 2, CacheEntries: 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			require.NoError(t, r.callTimes(t, tt.calls))

			status, err := extension.NewStatuses(r.ext).Status(demoID)

			require.NoError(t, err)
			status.P50Millis, status.P95Millis = 0, 0
			require.Equal(t, tt.want, status)
		})
	}
}

func TestBootPassRun(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)

	require.NoError(t, extension.NewBootPass(r.ext).Run(t.Context()))
}
