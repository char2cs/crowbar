package codec

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/style"
	"github.com/char2cs/crowbar/extensions/git/internal/host/wit"
)

func DecodeFolder(folder types.Folder) spec.Folder {
	return spec.Folder{
		Spec:     decodeSpec(folder.Spec),
		ID:       folder.ID,
		Rev:      folder.Rev,
		Detached: folder.Detached,
	}
}

func DecodeFolders(folders cm.List[types.Folder]) (decoded []spec.Folder) {
	decoded = make([]spec.Folder, 0, folders.Len())
	for _, folder := range folders.Slice() {
		decoded = append(decoded, DecodeFolder(folder))
	}
	return decoded
}

func decodeSpec(specValue types.FolderSpec) spec.Spec {
	return spec.Spec{
		SpaceID:   specValue.SpaceID,
		Key:       string(specValue.Key),
		Parent:    wit.TextPointer(specValue.Parent),
		Path:      wit.Pointer(specValue.Path),
		Style:     decodeStyle(specValue.Style),
		State:     decodeState(specValue.State),
		ForThread: wit.Pointer(specValue.ForThread),
	}
}

func decodeStyle(styleValue types.Style) style.Style {
	return style.Style{
		Icon:      styleValue.Icon,
		Font:      style.Font(styleValue.Font.String()),
		Label:     styleValue.Label,
		Subtext:   wit.Pointer(styleValue.Subtext),
		TitleFrom: style.TitleFrom(styleValue.TitleFrom.String()),
		View:      wit.Pointer(styleValue.View),
	}
}

func decodeState(state types.FolderState) spec.State {
	if detail := state.Busy(); detail != nil {
		return spec.State{Phase: spec.PhaseBusy, Detail: *detail}
	}
	if detail := state.Failed(); detail != nil {
		return spec.State{Phase: spec.PhaseFailed, Detail: *detail}
	}
	return spec.State{Phase: spec.PhaseReady}
}
