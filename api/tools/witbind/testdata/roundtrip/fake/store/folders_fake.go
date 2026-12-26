//go:build roundtrip

package store

import (
	"context"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/fixture"

	rtfolders "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/folders"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/verify"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type foldersFake struct{ v *verify.Verifier }

func NewFolders(v *verify.Verifier) rtfolders.Host {
	return foldersFake{v: v}
}

func folderSpec() rttypes.FolderSpec {
	return rttypes.FolderSpec{
		SpaceId: "space-1",
		Key:     "fk",
		Parent:  verify.Ptr("pk"),
		Path:    verify.Ptr("/p"),
		Style: rttypes.Style{
			Icon:      "git",
			Font:      rttypes.FontMono,
			Label:     "Git",
			Subtext:   verify.Ptr("sub"),
			TitleFrom: rttypes.TitleFromLabel,
			View:      verify.Ptr("view"),
		},
		State:     rttypes.FolderStateBusy{Value: "working"},
		ForThread: verify.Ptr("th"),
	}
}

func plainSpec(
	font rttypes.Font,
	state rttypes.FolderState,
) rttypes.FolderSpec {
	return rttypes.FolderSpec{
		SpaceId: "space-1",
		Key:     "fk2",
		Style:   rttypes.Style{Font: font, Label: "Plain", TitleFrom: rttypes.TitleFromThread},
		State:   state,
	}
}

func busyFolder() rttypes.Folder {
	return rttypes.Folder{Spec: folderSpec(), Id: "id-1", Rev: fixture.FolderRevision, Detached: true}
}

func folderList() []rttypes.Folder {
	return []rttypes.Folder{
		busyFolder(),
		{Spec: plainSpec(rttypes.FontHeading, rttypes.FolderStateReady{}), Id: "id-2"},
		{Spec: plainSpec(rttypes.FontText, rttypes.FolderStateFailed{Value: "broken"}), Id: "id-3", Rev: 1},
	}
}

func (f foldersFake) Upsert(
	_ context.Context,
	spec rttypes.FolderSpec,
	expectedRev *uint64,
) (
	rtabi.Result[rttypes.Folder, rttypes.Error],
	error,
) {
	got := []any{spec, expectedRev}
	return verify.Reply(f.v, "folders.upsert", got, []any{folderSpec(), verify.Ptr(fixture.FolderRevision)}, busyFolder())
}

func (f foldersFake) Remove(
	_ context.Context,
	spaceID string,
	key string,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return verify.ReplyUnit(f.v, "folders.remove", []string{spaceID, key}, []string{"space-1", "fk"})
}

func (f foldersFake) List(
	_ context.Context,
	spaceID string,
) (
	rtabi.Result[[]rttypes.Folder, rttypes.Error],
	error,
) {
	return verify.Reply(f.v, "folders.list", spaceID, "space-1", folderList())
}

func (f foldersFake) AllocatePath(
	_ context.Context,
	spaceID string,
	hint string,
) (
	rtabi.Result[string, rttypes.Error],
	error,
) {
	return verify.Reply(f.v, "folders.allocate-path", []string{spaceID, hint}, []string{"space-1", "hint"}, "/alloc")
}

func (f foldersFake) PutIcon(
	_ context.Context,
	image []uint8,
) (
	rtabi.Result[string, rttypes.Error],
	error,
) {
	return verify.Reply(f.v, "folders.put-icon", image, []uint8{1, 2, 255}, "icon-1")
}

func (f foldersFake) SetIgnorePatterns(
	_ context.Context,
	spaceID string,
	key string,
	patterns []string,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	got := []any{spaceID, key, patterns}
	return verify.ReplyUnit(f.v, "folders.set-ignore-patterns", got, []any{"space-1", "fk", []string{"a", "b/*"}})
}
