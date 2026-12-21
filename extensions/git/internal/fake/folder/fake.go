package folder

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"go.bytecodealliance.org/cm"

	witfolders "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/folders"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
)

const (
	folderIDPrefix  = "folder-"
	iconPrefix      = "image:"
	refSeparator    = "\x00"
	missingFolderOp = "no folder with key "
)

type Fake struct {
	faults      *fault.Fake
	root        string
	folders     map[string]Folder
	generations map[string]int
	allocations []Allocation
	ignores     map[string][]string
	icons       map[string][]byte
	issued      int
}

func NewFolders(
	faults *fault.Fake,
	root string,
) *Fake {
	return &Fake{
		faults:      faults,
		root:        root,
		folders:     map[string]Folder{},
		generations: map[string]int{},
		ignores:     map[string][]string{},
		icons:       map[string][]byte{},
	}
}

func (f *Fake) Upsert(
	spec Spec,
	expectedRev *uint64,
) (
	folder Folder,
	err error,
) {
	if err = f.faults.Trip(fault.CallFoldersUpsert); err != nil {
		return Folder{}, err
	}
	slot := folderRef(spec.SpaceID, spec.Key)
	folder = f.folders[slot]
	if expectedRev != nil && *expectedRev != folder.Rev {
		return Folder{}, fault.Conflict(folder.Rev)
	}
	if folder.ID == "" {
		f.issued++
		folder.ID = fmt.Sprintf("%s%d", folderIDPrefix, f.issued)
	}
	folder.Spec = spec
	folder.Rev++
	f.folders[slot] = folder
	return folder, nil
}

func (f *Fake) Remove(
	spaceID string,
	key string,
) error {
	if err := f.faults.Trip(fault.CallFoldersRemove); err != nil {
		return err
	}
	slot := folderRef(spaceID, key)
	if _, found := f.folders[slot]; !found {
		return fault.NewError(fault.KindNotFound, missingFolderOp+key)
	}
	delete(f.folders, slot)
	return nil
}

func (f *Fake) List(spaceID string) (
	listed []Folder,
	err error,
) {
	if err = f.faults.Trip(fault.CallFoldersList); err != nil {
		return nil, err
	}
	return f.inSpace(spaceID), nil
}

func (f *Fake) Find(
	spaceID string,
	key string,
) (
	folder Folder,
	found bool,
) {
	folder, found = f.folders[folderRef(spaceID, key)]
	return folder, found
}

func (f *Fake) AllocatePath(
	spaceID string,
	hint string,
) (
	path string,
	err error,
) {
	if err = f.faults.Trip(fault.CallFoldersAllocate); err != nil {
		return "", err
	}
	f.generations[hint]++
	path = fmt.Sprintf("%s.%d", filepath.Join(f.root, hint), f.generations[hint])
	f.allocations = append(f.allocations, Allocation{SpaceID: spaceID, Hint: hint, Path: path})
	return path, nil
}

func (f *Fake) Allocations() []Allocation {
	return slices.Clone(f.allocations)
}

func (f *Fake) PutIcon(image []byte) (
	reference string,
	err error,
) {
	if err = f.faults.Trip(fault.CallFoldersPutIcon); err != nil {
		return "", err
	}
	digest := sha256.Sum256(image)
	reference = iconPrefix + hex.EncodeToString(digest[:])
	f.icons[reference] = slices.Clone(image)
	return reference, nil
}

func (f *Fake) Icon(reference string) (
	image []byte,
	found bool,
) {
	image, found = f.icons[reference]
	return slices.Clone(image), found
}

func (f *Fake) SetIgnorePatterns(
	spaceID string,
	key string,
	patterns []string,
) error {
	if err := f.faults.Trip(fault.CallFoldersIgnore); err != nil {
		return err
	}
	slot := folderRef(spaceID, key)
	if _, found := f.folders[slot]; !found {
		return fault.NewError(fault.KindNotFound, missingFolderOp+key)
	}
	f.ignores[slot] = slices.Clone(patterns)
	return nil
}

func (f *Fake) IgnorePatterns(
	spaceID string,
	key string,
) []string {
	return slices.Clone(f.ignores[folderRef(spaceID, key)])
}

func (f *Fake) inSpace(spaceID string) (listed []Folder) {
	prefix := spaceID + refSeparator
	slots := slices.DeleteFunc(slices.Collect(maps.Keys(f.folders)), func(slot string) bool {
		return !strings.HasPrefix(slot, prefix)
	})
	slices.Sort(slots)
	listed = make([]Folder, 0, len(slots))
	for _, slot := range slots {
		listed = append(listed, f.folders[slot])
	}
	return listed
}

func folderRef(
	spaceID string,
	key string,
) string {
	return spaceID + refSeparator + key
}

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
	var failure fault.Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	switch failure.Kind {
	case fault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case fault.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case fault.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case fault.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case fault.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case fault.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case fault.KindTimeout:
		return types.ErrorTimeout()
	case fault.KindCancelled:
		return types.ErrorCancelled()
	case fault.KindFull:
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
