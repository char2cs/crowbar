package folder

import (
	"errors"

	witfolders "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/folders"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	fakefault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"go.bytecodealliance.org/cm"
)

func Table(store *Fake) hostfolder.Imports {
	return hostfolder.Imports{
		Upsert: func(
			spec types.FolderSpec,
			expectedRev cm.Option[uint64],
		) cm.Result[witfolders.FolderShape, types.Folder, types.Error] {
			stored, err := store.Upsert(tfolderToFakeSpec(spec), expectedRev.Some())
			if err != nil {
				return cm.Err[cm.Result[witfolders.FolderShape, types.Folder, types.Error]](tfolderToBindingError(err))
			}
			return cm.OK[cm.Result[witfolders.FolderShape, types.Folder, types.Error]](tfolderToBindingFolder(stored))
		},
		Remove: func(
			spaceID string,
			key types.FolderKey,
		) cm.Result[types.Error, struct{}, types.Error] {
			return tfolderToUnit(store.Remove(spaceID, string(key)))
		},
		List: func(spaceID string) cm.Result[witfolders.ErrorShape, cm.List[types.Folder], types.Error] {
			listed, err := store.List(spaceID)
			if err != nil {
				return cm.Err[cm.Result[witfolders.ErrorShape, cm.List[types.Folder], types.Error]](tfolderToBindingError(err))
			}
			bound := make([]types.Folder, 0, len(listed))
			for _, folder := range listed {
				bound = append(bound, tfolderToBindingFolder(folder))
			}
			return cm.OK[cm.Result[witfolders.ErrorShape, cm.List[types.Folder], types.Error]](cm.ToList(bound))
		},
		AllocatePath: func(
			spaceID string,
			hint string,
		) cm.Result[witfolders.ErrorShape, string, types.Error] {
			return tfolderToText(store.AllocatePath(spaceID, hint))
		},
		PutIcon: func(image cm.List[uint8]) cm.Result[witfolders.ErrorShape, string, types.Error] {
			return tfolderToText(store.PutIcon(image.Slice()))
		},
		SetIgnorePatterns: func(
			spaceID string,
			key types.FolderKey,
			patterns cm.List[string],
		) cm.Result[types.Error, struct{}, types.Error] {
			return tfolderToUnit(store.SetIgnorePatterns(spaceID, string(key), patterns.Slice()))
		},
	}
}

func tfolderToUnit(err error) cm.Result[types.Error, struct{}, types.Error] {
	if err != nil {
		return cm.Err[cm.Result[types.Error, struct{}, types.Error]](tfolderToBindingError(err))
	}
	return cm.OK[cm.Result[types.Error, struct{}, types.Error]](struct{}{})
}

func tfolderToText(
	text string,
	err error,
) cm.Result[witfolders.ErrorShape, string, types.Error] {
	if err != nil {
		return cm.Err[cm.Result[witfolders.ErrorShape, string, types.Error]](tfolderToBindingError(err))
	}
	return cm.OK[cm.Result[witfolders.ErrorShape, string, types.Error]](text)
}

func tfolderToBindingError(err error) types.Error {
	var failure fakefault.Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	switch failure.Kind {
	case fakefault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case fakefault.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case fakefault.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case fakefault.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case fakefault.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case fakefault.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case fakefault.KindTimeout:
		return types.ErrorTimeout()
	case fakefault.KindCancelled:
		return types.ErrorCancelled()
	case fakefault.KindFull:
		return types.ErrorFull()
	}
	return types.ErrorFailed(failure.Message)
}

func tfolderToFakeSpec(spec types.FolderSpec) Spec {
	return Spec{
		SpaceID:   spec.SpaceID,
		Key:       string(spec.Key),
		Parent:    tfolderToFakeKey(spec.Parent),
		Path:      spec.Path.Some(),
		Style:     tfolderToFakeStyle(spec.Style),
		State:     tfolderToFakeState(spec.State),
		ForThread: spec.ForThread.Some(),
	}
}

func tfolderToFakeKey(key cm.Option[types.FolderKey]) *string {
	held := key.Some()
	if held == nil {
		return nil
	}
	tfolderText := string(*held)
	return &tfolderText
}

func tfolderToFakeStyle(style types.Style) Style {
	return Style{
		Icon:      style.Icon,
		Font:      style.Font.String(),
		Label:     style.Label,
		Subtext:   style.Subtext.Some(),
		TitleFrom: style.TitleFrom.String(),
		View:      style.View.Some(),
	}
}

func tfolderToFakeState(state types.FolderState) State {
	if detail := state.Busy(); detail != nil {
		return State{Phase: PhaseBusy, Detail: *detail}
	}
	if detail := state.Failed(); detail != nil {
		return State{Phase: PhaseFailed, Detail: *detail}
	}
	return State{Phase: PhaseReady}
}

func tfolderToBindingFolder(folder Folder) types.Folder {
	return types.Folder{
		Spec:     tfolderToBindingSpec(folder.Spec),
		ID:       folder.ID,
		Rev:      folder.Rev,
		Detached: folder.Detached,
	}
}

func tfolderToBindingSpec(spec Spec) types.FolderSpec {
	return types.FolderSpec{
		SpaceID:   spec.SpaceID,
		Key:       types.FolderKey(spec.Key),
		Parent:    tfolderToBindingKey(spec.Parent),
		Path:      tfolderToOption(spec.Path),
		Style:     tfolderToBindingStyle(spec.Style),
		State:     tfolderToBindingState(spec.State),
		ForThread: tfolderToOption(spec.ForThread),
	}
}

func tfolderToOption(value *string) cm.Option[string] {
	if value == nil {
		return cm.None[string]()
	}
	return cm.Some(*value)
}

func tfolderToBindingKey(key *string) cm.Option[types.FolderKey] {
	if key == nil {
		return cm.None[types.FolderKey]()
	}
	return cm.Some(types.FolderKey(*key))
}

func tfolderToBindingStyle(style Style) types.Style {
	return types.Style{
		Icon:      style.Icon,
		Font:      tfolderToBindingFont(style.Font),
		Label:     style.Label,
		Subtext:   tfolderToOption(style.Subtext),
		TitleFrom: tfolderToBindingTitleFrom(style.TitleFrom),
		View:      tfolderToOption(style.View),
	}
}

func tfolderToBindingFont(font string) types.Font {
	switch font {
	case "heading":
		return types.FontHeading
	case "mono":
		return types.FontMono
	}
	return types.FontText
}

func tfolderToBindingTitleFrom(source string) types.TitleFrom {
	if source == "thread" {
		return types.TitleFromThread
	}
	return types.TitleFromLabel
}

func tfolderToBindingState(state State) types.FolderState {
	switch state.Phase {
	case PhaseBusy:
		return types.FolderStateBusy(state.Detail)
	case PhaseFailed:
		return types.FolderStateFailed(state.Detail)
	}
	return types.FolderStateReady()
}
