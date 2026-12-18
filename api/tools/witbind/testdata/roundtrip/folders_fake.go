//go:build roundtrip

package roundtrip

import (
	"context"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

const folderRevision = uint64(1) << 40

type foldersFake struct{ v *Verifier }

func folderSpec() rttypes.FolderSpec {
	return rttypes.FolderSpec{
		SpaceId: "space-1",
		Key:     "fk",
		Parent:  ptr("pk"),
		Path:    ptr("/p"),
		Style: rttypes.Style{
			Icon:      "git",
			Font:      rttypes.FontMono,
			Label:     "Git",
			Subtext:   ptr("sub"),
			TitleFrom: rttypes.TitleFromLabel,
			View:      ptr("view"),
		},
		State:     rttypes.FolderStateBusy{Value: "working"},
		ForThread: ptr("th"),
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
	return rttypes.Folder{Spec: folderSpec(), Id: "id-1", Rev: folderRevision, Detached: true}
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
	return reply(f.v, "folders.upsert", got, []any{folderSpec(), ptr(folderRevision)}, busyFolder())
}

func (f foldersFake) Remove(
	_ context.Context,
	spaceID string,
	key string,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return replyUnit(f.v, "folders.remove", []string{spaceID, key}, []string{"space-1", "fk"})
}

func (f foldersFake) List(
	_ context.Context,
	spaceID string,
) (
	rtabi.Result[[]rttypes.Folder, rttypes.Error],
	error,
) {
	return reply(f.v, "folders.list", spaceID, "space-1", folderList())
}

func (f foldersFake) AllocatePath(
	_ context.Context,
	spaceID string,
	hint string,
) (
	rtabi.Result[string, rttypes.Error],
	error,
) {
	return reply(f.v, "folders.allocate-path", []string{spaceID, hint}, []string{"space-1", "hint"}, "/alloc")
}

func (f foldersFake) PutIcon(
	_ context.Context,
	image []uint8,
) (
	rtabi.Result[string, rttypes.Error],
	error,
) {
	return reply(f.v, "folders.put-icon", image, []uint8{1, 2, 255}, "icon-1")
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
	return replyUnit(f.v, "folders.set-ignore-patterns", got, []any{"space-1", "fk", []string{"a", "b/*"}})
}
