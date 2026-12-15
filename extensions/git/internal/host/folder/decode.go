package folder

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/lift"
)

func decodeFolder(folder types.Folder) Folder {
	return Folder{
		Spec:     decodeSpec(folder.Spec),
		ID:       folder.ID,
		Rev:      folder.Rev,
		Detached: folder.Detached,
	}
}

func decodeFolders(folders cm.List[types.Folder]) (decoded []Folder) {
	decoded = make([]Folder, 0, folders.Len())
	for _, folder := range folders.Slice() {
		decoded = append(decoded, decodeFolder(folder))
	}
	return decoded
}

func decodeSpec(spec types.FolderSpec) Spec {
	return Spec{
		SpaceID:   spec.SpaceID,
		Key:       string(spec.Key),
		Parent:    lift.KeyPointer(spec.Parent),
		Path:      lift.Pointer(spec.Path),
		Style:     decodeStyle(spec.Style),
		State:     decodeState(spec.State),
		ForThread: lift.Pointer(spec.ForThread),
	}
}

func decodeStyle(style types.Style) Style {
	return Style{
		Icon:      style.Icon,
		Font:      Font(style.Font.String()),
		Label:     style.Label,
		Subtext:   lift.Pointer(style.Subtext),
		TitleFrom: TitleFrom(style.TitleFrom.String()),
		View:      lift.Pointer(style.View),
	}
}

func decodeState(state types.FolderState) State {
	if detail := state.Busy(); detail != nil {
		return State{Phase: PhaseBusy, Detail: *detail}
	}
	if detail := state.Failed(); detail != nil {
		return State{Phase: PhaseFailed, Detail: *detail}
	}
	return State{Phase: PhaseReady}
}
