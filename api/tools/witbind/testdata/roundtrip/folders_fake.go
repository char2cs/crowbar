//go:build roundtrip

package roundtrip

import (
	"context"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

const folderRevision = uint64(1) << 40

type foldersFake struct{ v *Verifier }

func folderSpec() bindings.FolderSpec {
	return bindings.FolderSpec{
		SpaceId: "space-1",
		Key:     "fk",
		Parent:  ptr("pk"),
		Path:    ptr("/p"),
		Style: bindings.Style{
			Icon:      "git",
			Font:      bindings.FontMono,
			Label:     "Git",
			Subtext:   ptr("sub"),
			TitleFrom: bindings.TitleFromLabel,
			View:      ptr("view"),
		},
		State:     bindings.FolderStateBusy{Value: "working"},
		ForThread: ptr("th"),
	}
}

func plainSpec(
	font bindings.Font,
	state bindings.FolderState,
) bindings.FolderSpec {
	return bindings.FolderSpec{
		SpaceId: "space-1",
		Key:     "fk2",
		Style:   bindings.Style{Font: font, Label: "Plain", TitleFrom: bindings.TitleFromThread},
		State:   state,
	}
}

func busyFolder() bindings.Folder {
	return bindings.Folder{Spec: folderSpec(), Id: "id-1", Rev: folderRevision, Detached: true}
}

func folderList() []bindings.Folder {
	return []bindings.Folder{
		busyFolder(),
		{Spec: plainSpec(bindings.FontHeading, bindings.FolderStateReady{}), Id: "id-2"},
		{Spec: plainSpec(bindings.FontText, bindings.FolderStateFailed{Value: "broken"}), Id: "id-3", Rev: 1},
	}
}

func (f foldersFake) Upsert(
	_ context.Context,
	spec bindings.FolderSpec,
	expectedRev *uint64,
) (
	bindings.Result[bindings.Folder, bindings.Error],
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
	bindings.Result[bindings.Unit, bindings.Error],
	error,
) {
	return replyUnit(f.v, "folders.remove", []string{spaceID, key}, []string{"space-1", "fk"})
}

func (f foldersFake) List(
	_ context.Context,
	spaceID string,
) (
	bindings.Result[[]bindings.Folder, bindings.Error],
	error,
) {
	return reply(f.v, "folders.list", spaceID, "space-1", folderList())
}

func (f foldersFake) AllocatePath(
	_ context.Context,
	spaceID string,
	hint string,
) (
	bindings.Result[string, bindings.Error],
	error,
) {
	return reply(f.v, "folders.allocate-path", []string{spaceID, hint}, []string{"space-1", "hint"}, "/alloc")
}

func (f foldersFake) PutIcon(
	_ context.Context,
	image []uint8,
) (
	bindings.Result[string, bindings.Error],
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
	bindings.Result[bindings.Unit, bindings.Error],
	error,
) {
	got := []any{spaceID, key, patterns}
	return replyUnit(f.v, "folders.set-ignore-patterns", got, []any{"space-1", "fk", []string{"a", "b/*"}})
}
