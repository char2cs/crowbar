package rootfix

import (
	"errors"
	"testing"

	"go.bytecodealliance.org/cm"

	witfolders "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/folders"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
)

type (
	folderResult = cm.Result[witfolders.FolderShape, types.Folder, types.Error]
	ListResult   = cm.Result[witfolders.ErrorShape, cm.List[types.Folder], types.Error]
	textResult   = cm.Result[witfolders.ErrorShape, string, types.Error]
	unitResult   = cm.Result[types.Error, struct{}, types.Error]
)

func NewPort(t *testing.T) (
	port *folder.Port,
	host *fake.Host,
) {
	t.Helper()
	host = fake.NewHost(t.TempDir())
	return folder.New(TableOver(host.Folders)), host
}

func TableOver(store *fake.Folders) folder.Imports {
	return folder.Imports{
		Upsert: func(
			spec types.FolderSpec,
			expectedRev cm.Option[uint64],
		) folderResult {
			stored, err := store.Upsert(toFakeSpec(spec), expectedRev.Some())
			if err != nil {
				return cm.Err[folderResult](toBindingError(err))
			}
			return cm.OK[folderResult](toBindingFolder(stored))
		},
		Remove: func(
			spaceID string,
			key types.FolderKey,
		) unitResult {
			return toUnit(store.Remove(spaceID, string(key)))
		},
		List: func(spaceID string) ListResult {
			listed, err := store.List(spaceID)
			if err != nil {
				return cm.Err[ListResult](toBindingError(err))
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
		) textResult {
			return toText(store.AllocatePath(spaceID, hint))
		},
		PutIcon: func(image cm.List[uint8]) textResult {
			return toText(store.PutIcon(image.Slice()))
		},
		SetIgnorePatterns: func(
			spaceID string,
			key types.FolderKey,
			patterns cm.List[string],
		) unitResult {
			return toUnit(store.SetIgnorePatterns(spaceID, string(key), patterns.Slice()))
		},
	}
}

func toUnit(err error) unitResult {
	if err != nil {
		return cm.Err[unitResult](toBindingError(err))
	}
	return cm.OK[unitResult](struct{}{})
}

func toText(
	text string,
	err error,
) textResult {
	if err != nil {
		return cm.Err[textResult](toBindingError(err))
	}
	return cm.OK[textResult](text)
}

func toBindingError(err error) types.Error {
	var failure fake.Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	switch failure.Kind {
	case fake.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case fake.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case fake.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case fake.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case fake.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case fake.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case fake.KindTimeout:
		return types.ErrorTimeout()
	case fake.KindCancelled:
		return types.ErrorCancelled()
	case fake.KindFull:
		return types.ErrorFull()
	}
	return types.ErrorFailed(failure.Message)
}

func toFakeSpec(spec types.FolderSpec) fake.FolderSpec {
	return fake.FolderSpec{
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

func toFakeStyle(style types.Style) fake.Style {
	return fake.Style{
		Icon:      style.Icon,
		Font:      style.Font.String(),
		Label:     style.Label,
		Subtext:   style.Subtext.Some(),
		TitleFrom: style.TitleFrom.String(),
		View:      style.View.Some(),
	}
}

func toFakeState(state types.FolderState) fake.FolderState {
	if detail := state.Busy(); detail != nil {
		return fake.FolderState{Phase: fake.PhaseBusy, Detail: *detail}
	}
	if detail := state.Failed(); detail != nil {
		return fake.FolderState{Phase: fake.PhaseFailed, Detail: *detail}
	}
	return fake.FolderState{Phase: fake.PhaseReady}
}

func toBindingFolder(folder fake.Folder) types.Folder {
	return types.Folder{
		Spec:     toBindingSpec(folder.Spec),
		ID:       folder.ID,
		Rev:      folder.Rev,
		Detached: folder.Detached,
	}
}

func toBindingSpec(spec fake.FolderSpec) types.FolderSpec {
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

func toBindingStyle(style fake.Style) types.Style {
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

func toBindingState(state fake.FolderState) types.FolderState {
	switch state.Phase {
	case fake.PhaseBusy:
		return types.FolderStateBusy(state.Detail)
	case fake.PhaseFailed:
		return types.FolderStateFailed(state.Detail)
	}
	return types.FolderStateReady()
}

func RepoSpec(
	space string,
	key string,
) spec.Spec {
	return spec.Spec{
		SpaceID: space,
		Key:     key,
		Style:   style.Style{Font: style.FontText, Label: key, TitleFrom: style.TitleFromLabel},
		State:   spec.State{Phase: spec.PhaseReady},
	}
}

func RequireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
