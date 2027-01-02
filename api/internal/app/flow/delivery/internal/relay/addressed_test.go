package relay_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestAddressedFacts(t *testing.T) {
	mine := []byte(`{"owner":"git"}`)
	theirs := []byte(`{"owner":"other"}`)
	tests := []struct {
		name string
		fact event.Fact
		want bool
	}{
		{name: "a created folder of its own", fact: event.Fact{ID: "e", Name: event.FolderCreated, Target: "repo", Payload: mine}, want: true},
		{name: "a changed folder of its own", fact: event.Fact{ID: "e", Name: event.FolderChanged, Target: "repo", Payload: mine}, want: true},
		{name: "a deleted folder of its own", fact: event.Fact{ID: "e", Name: event.FolderDeleted, Target: "repo", Payload: mine}, want: true},
		{name: "a created folder of another", fact: event.Fact{ID: "e", Name: event.FolderCreated, Target: "repo", Payload: theirs}},
		{name: "a changed folder of another", fact: event.Fact{ID: "e", Name: event.FolderChanged, Target: "repo", Payload: theirs}},
		{name: "a deleted folder of another", fact: event.Fact{ID: "e", Name: event.FolderDeleted, Target: "repo", Payload: theirs}},
		{name: "a folder fact naming no owner", fact: event.Fact{ID: "e", Name: event.FolderChanged, Target: "repo"}},
		{name: "a setting of its own", fact: event.Fact{ID: "e", Name: event.SettingChanged, Target: "git.key"}, want: true},
		{name: "a setting of another", fact: event.Fact{ID: "e", Name: event.SettingChanged, Target: "other.key"}},
		{name: "a global setting", fact: event.Fact{ID: "e", Name: event.SettingChanged, Target: "theme"}},
		{name: "a permission granted to it", fact: event.Fact{ID: "e", Name: event.PermissionGranted, Target: "git"}, want: true},
		{name: "a permission granted to another", fact: event.Fact{ID: "e", Name: event.PermissionGranted, Target: "other"}},
		{name: "a fact no rule narrows", fact: event.Fact{ID: "e", Name: event.SpaceOpened, Target: "s1"}, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := newDeliverRig()
			rig.roster.subs[gitID] = []event.Name{tc.fact.Name}
			require.NoError(t, rig.relay.Start(t.Context()))

			require.NoError(t, rig.bus.subscriptions[gitName].handler(t.Context(), tc.fact))

			assert.Equal(t, tc.want, len(rig.extensions.sent)+len(rig.extensions.announced) == 1)
		})
	}
}

type threadCase struct {
	name string
	fact event.Fact
	held *threadview.Info
	to   []domainextension.ID
}

func TestAddressedThreadFacts(t *testing.T) {
	fact := func(
		name event.Name,
		payload string,
	) event.Fact {
		return event.Fact{ID: "e", Name: name, Target: "t1", Space: testSpace, Payload: []byte(payload)}
	}
	held := func(
		creator domainextension.ID,
		folderID string,
	) *threadview.Info {
		return &threadview.Info{ID: "t1", SpaceID: testSpace, FolderID: folderID, CreatedBy: creator}
	}
	git := []domainextension.ID{gitID}
	other := []domainextension.ID{otherID}
	both := []domainextension.ID{gitID, otherID}
	created := fact(event.ThreadCreated, "{}")
	changed := fact(event.ThreadChanged, "{}")
	movedOut := fact(event.ThreadMoved, `{"thread":"t1","from":"repo","to":"mine"}`)
	tests := []threadCase{
		{name: "its own thread in a folder of the user", fact: created, held: held(gitID, "mine"), to: git},
		{name: "a thread another extension made", fact: changed, held: held(otherID, "mine"), to: other},
		{name: "a thread of the user outside every owned folder", fact: changed, held: held("", "mine")},
		{name: "a thread of the user at the root", fact: changed, held: held("", "")},
		{name: "a thread in a folder the extension owns", fact: changed, held: held("", "repo"), to: git},
		{name: "a thread nested in user folders under an owned one", fact: changed, held: held("", "deep"), to: git},
		{name: "a thread under a folder of another", fact: changed, held: held("", "elsewhere"), to: other},
		{name: "a thread made by one inside a folder of another", fact: changed, held: held(gitID, "theirs"), to: both},
		{name: "a thread of the user the extension asked to move", fact: changed, held: &threadview.Info{ID: "t1", SpaceID: testSpace, FolderID: "mine", MovedBy: gitID}, to: git},
		{name: "a move due", fact: fact(event.ThreadMoveDue, "{}"), held: held("", "repo"), to: git},
		{name: "moved out of an owned folder", fact: movedOut, held: held("", "mine"), to: git},
		{
			name: "moved out from below an owned folder",
			fact: fact(event.ThreadMoved, `{"thread":"t1","from":"deep","to":"theirs"}`),
			held: held("", "theirs"),
			to:   both,
		},
		{name: "gone", fact: changed},
		{name: "gone after a move out of an owned folder", fact: movedOut, to: git},
		{name: "deleted and made by the extension", fact: fact(event.ThreadDeleted, `{"createdBy":"git"}`), to: git},
		{name: "deleted from below an owned folder", fact: fact(event.ThreadDeleted, `{"folderId":"deep","folderOwner":"git"}`), to: git},
		{name: "deleted with a folder that is gone by delivery", fact: fact(event.ThreadDeleted, `{"folderId":"removed","folderOwner":"git"}`), to: git},
		{name: "deleted from a folder of the user", fact: fact(event.ThreadDeleted, `{"folderId":"mine"}`)},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c threadCase) check(t *testing.T) {
	rig := newDeliverRig()
	rig.roster.ids = []domainextension.ID{gitID, otherID}
	rig.roster.subs[gitID] = []event.Name{c.fact.Name}
	rig.roster.subs[otherID] = []event.Name{c.fact.Name}
	if c.held != nil {
		rig.threads.held[thread.ID("t1")] = *c.held
	}
	require.NoError(t, rig.relay.Start(t.Context()))

	require.NoError(t, rig.bus.subscriptions[gitName].handler(t.Context(), c.fact))
	require.NoError(t, rig.bus.subscriptions[otherName].handler(t.Context(), c.fact))

	var got []domainextension.ID
	for _, sent := range rig.extensions.sent {
		got = append(got, sent.id)
	}
	slices.Sort(got)
	assert.Equal(t, c.to, got)
}
