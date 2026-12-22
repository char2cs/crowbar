package folderfake

import (
	"go.bytecodealliance.org/cm"

	witfolders "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/folders"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/host/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type (
	ListResult = cm.Result[witfolders.ErrorShape, cm.List[types.Folder], types.Error]
)

func NewPort(dir string) (
	reader folder.Reader,
	writer folder.Writer,
	reviser folder.Reviser,
	host *fake.Host,
) {
	host = fake.NewHost(dir)
	reader, writer, reviser = folder.New(TableOver(host.Folders), unobserved{})
	return reader, writer, reviser, host
}

type unobserved struct{}

func (unobserved) Written(spec.Folder) {}

func TableOver(store *domainfolder.Fake) folder.Imports {
	return folder.Imports{
		Upsert: func(
			wire types.FolderSpec,
			expectedRev cm.Option[uint64],
		) cm.Result[witfolders.FolderShape, types.Folder, types.Error] {
			stored, err := store.Upsert(toFakeSpec(wire), expectedRev.Some())
			if err != nil {
				return cm.Err[cm.Result[witfolders.FolderShape, types.Folder, types.Error]](fault.Wire(err))
			}
			return cm.OK[cm.Result[witfolders.FolderShape, types.Folder, types.Error]](toBindingFolder(stored))
		},
		Remove: func(
			spaceID string,
			key types.FolderKey,
		) cm.Result[types.Error, struct{}, types.Error] {
			return toUnit(store.Remove(spaceID, string(key)))
		},
		List: func(spaceID string) ListResult {
			listed, err := store.List(spaceID)
			if err != nil {
				return cm.Err[ListResult](fault.Wire(err))
			}
			bound := make([]types.Folder, 0, len(listed))
			for _, folder := range listed {
				bound = append(bound, toBindingFolder(folder))
			}
			return cm.OK[ListResult](cm.ToList(bound))
		},
		AllocatePath: func(
			spaceID string,
			hint string,
		) cm.Result[witfolders.ErrorShape, string, types.Error] {
			return toText(store.AllocatePath(spaceID, hint))
		},
		PutIcon: func(image cm.List[uint8]) cm.Result[witfolders.ErrorShape, string, types.Error] {
			return toText(store.PutIcon(image.Slice()))
		},
		SetIgnorePatterns: func(
			spaceID string,
			key types.FolderKey,
			patterns cm.List[string],
		) cm.Result[types.Error, struct{}, types.Error] {
			return toUnit(store.SetIgnorePatterns(spaceID, string(key), patterns.Slice()))
		},
	}
}

func toUnit(err error) cm.Result[types.Error, struct{}, types.Error] {
	if err != nil {
		return cm.Err[cm.Result[types.Error, struct{}, types.Error]](fault.Wire(err))
	}
	return cm.OK[cm.Result[types.Error, struct{}, types.Error]](struct{}{})
}

func toText(
	text string,
	err error,
) cm.Result[witfolders.ErrorShape, string, types.Error] {
	if err != nil {
		return cm.Err[cm.Result[witfolders.ErrorShape, string, types.Error]](fault.Wire(err))
	}
	return cm.OK[cm.Result[witfolders.ErrorShape, string, types.Error]](text)
}

func toFakeSpec(spec types.FolderSpec) domainfolder.Spec {
	return domainfolder.Spec{
		SpaceID:   spec.SpaceID,
		Key:       string(spec.Key),
		Parent:    toFakeKey(spec.Parent),
		Path:      spec.Path.Some(),
		Style:     toFakeStyle(spec.Style),
		State:     toFakeState(spec.State),
		ForThread: spec.ForThread.Some(),
	}
}

func toFakeKey(key cm.Option[types.FolderKey]) *string {
	held := key.Some()
	if held == nil {
		return nil
	}
	text := string(*held)
	return &text
}

func toFakeStyle(style types.Style) domainfolder.Style {
	return domainfolder.Style{
		Icon:      style.Icon,
		Font:      style.Font.String(),
		Label:     style.Label,
		Subtext:   style.Subtext.Some(),
		TitleFrom: style.TitleFrom.String(),
		View:      style.View.Some(),
	}
}

func toFakeState(state types.FolderState) domainfolder.State {
	if detail := state.Busy(); detail != nil {
		return domainfolder.State{Phase: domainfolder.PhaseBusy, Detail: *detail}
	}
	if detail := state.Failed(); detail != nil {
		return domainfolder.State{Phase: domainfolder.PhaseFailed, Detail: *detail}
	}
	return domainfolder.State{Phase: domainfolder.PhaseReady}
}

func toBindingFolder(folder domainfolder.Folder) types.Folder {
	return types.Folder{
		Spec:     toBindingSpec(folder.Spec),
		ID:       folder.ID,
		Rev:      folder.Rev,
		Detached: folder.Detached,
	}
}

func toBindingSpec(spec domainfolder.Spec) types.FolderSpec {
	return types.FolderSpec{
		SpaceID:   spec.SpaceID,
		Key:       types.FolderKey(spec.Key),
		Parent:    toBindingKey(spec.Parent),
		Path:      toOption(spec.Path),
		Style:     toBindingStyle(spec.Style),
		State:     toBindingState(spec.State),
		ForThread: toOption(spec.ForThread),
	}
}

func toOption(value *string) cm.Option[string] {
	if value == nil {
		return cm.None[string]()
	}
	return cm.Some(*value)
}

func toBindingKey(key *string) cm.Option[types.FolderKey] {
	if key == nil {
		return cm.None[types.FolderKey]()
	}
	return cm.Some(types.FolderKey(*key))
}

func toBindingStyle(style domainfolder.Style) types.Style {
	return types.Style{
		Icon:      style.Icon,
		Font:      toBindingFont(style.Font),
		Label:     style.Label,
		Subtext:   toOption(style.Subtext),
		TitleFrom: toBindingTitleFrom(style.TitleFrom),
		View:      toOption(style.View),
	}
}

func toBindingFont(font string) types.Font {
	switch font {
	case "heading":
		return types.FontHeading
	case "mono":
		return types.FontMono
	}
	return types.FontText
}

func toBindingTitleFrom(source string) types.TitleFrom {
	if source == "thread" {
		return types.TitleFromThread
	}
	return types.TitleFromLabel
}

func toBindingState(state domainfolder.State) types.FolderState {
	switch state.Phase {
	case domainfolder.PhaseBusy:
		return types.FolderStateBusy(state.Detail)
	case domainfolder.PhaseFailed:
		return types.FolderStateFailed(state.Detail)
	}
	return types.FolderStateReady()
}
