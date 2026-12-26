package codec

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"
)

func DecodeFolder(
	release handover.Release,
	folder types.Folder,
) spec.Folder {
	return spec.Folder{
		Spec:     decodeSpec(release, folder.Spec),
		ID:       handover.Text(release, folder.ID),
		Rev:      folder.Rev,
		Detached: folder.Detached,
	}
}

func DecodeFolders(
	release handover.Release,
	folders cm.List[types.Folder],
) []spec.Folder {
	return handover.Records(release, folders, DecodeFolder)
}

func decodeSpec(
	release handover.Release,
	specValue types.FolderSpec,
) spec.Spec {
	return spec.Spec{
		SpaceID:   handover.Text(release, specValue.SpaceID),
		Key:       string(handover.Text(release, specValue.Key)),
		Parent:    handover.Optional(release, specValue.Parent),
		Path:      handover.Optional(release, specValue.Path),
		Style:     decodeStyle(release, specValue.Style),
		State:     decodeState(release, specValue.State),
		ForThread: handover.Optional(release, specValue.ForThread),
	}
}

func decodeStyle(
	release handover.Release,
	styleValue types.Style,
) style.Style {
	return style.Style{
		Icon:      handover.Text(release, styleValue.Icon),
		Font:      style.Font(styleValue.Font.String()),
		Label:     handover.Text(release, styleValue.Label),
		Subtext:   handover.Optional(release, styleValue.Subtext),
		TitleFrom: style.TitleFrom(styleValue.TitleFrom.String()),
		View:      handover.Optional(release, styleValue.View),
	}
}

func decodeState(
	release handover.Release,
	state types.FolderState,
) spec.State {
	if detail := state.Busy(); detail != nil {
		return spec.State{Phase: spec.PhaseBusy, Detail: handover.Text(release, *detail)}
	}
	if detail := state.Failed(); detail != nil {
		return spec.State{Phase: spec.PhaseFailed, Detail: handover.Text(release, *detail)}
	}
	return spec.State{Phase: spec.PhaseReady}
}
