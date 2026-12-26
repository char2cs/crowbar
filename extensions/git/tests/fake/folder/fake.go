package folder

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"go.bytecodealliance.org/cm"

	witfolders "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/folders"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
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
	if holdsAThread(folder.Spec) && movesPath(folder.Spec, spec) {
		return Folder{}, fault.NewError(fault.KindFailed, pathHeld)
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

const pathHeld = "a folder that holds threads keeps its path"

func holdsAThread(stored Spec) bool {
	return stored.Path != nil && stored.ForThread != nil
}

func movesPath(
	stored Spec,
	next Spec,
) bool {
	return next.Path == nil || *next.Path != *stored.Path
}

func folderRef(
	spaceID string,
	key string,
) string {
	return spaceID + refSeparator + key
}

func Table(store *Fake) hostfolder.Imports {
	return hostfolder.Imports{
		Release: handover.Free,
		Upsert: func(
			spec types.FolderSpec,
			expectedRev cm.Option[uint64],
		) cm.Result[witfolders.FolderShape, types.Folder, types.Error] {
			stored, err := store.Upsert(toFakeSpec(spec), expectedRev.Some())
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
		List: func(spaceID string) cm.Result[witfolders.ErrorShape, cm.List[types.Folder], types.Error] {
			listed, err := store.List(spaceID)
			if err != nil {
				return cm.Err[cm.Result[witfolders.ErrorShape, cm.List[types.Folder], types.Error]](fault.Wire(err))
			}
			bound := make([]types.Folder, 0, len(listed))
			for _, folder := range listed {
				bound = append(bound, toBindingFolder(folder))
			}
			return cm.OK[cm.Result[witfolders.ErrorShape, cm.List[types.Folder], types.Error]](cm.ToList(bound))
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

func toFakeSpec(spec types.FolderSpec) Spec {
	return Spec{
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

func toFakeStyle(style types.Style) Style {
	return Style{
		Icon:      style.Icon,
		Font:      style.Font.String(),
		Label:     style.Label,
		Subtext:   style.Subtext.Some(),
		TitleFrom: style.TitleFrom.String(),
		View:      style.View.Some(),
	}
}

func toFakeState(state types.FolderState) State {
	if detail := state.Busy(); detail != nil {
		return State{Phase: PhaseBusy, Detail: *detail}
	}
	if detail := state.Failed(); detail != nil {
		return State{Phase: PhaseFailed, Detail: *detail}
	}
	return State{Phase: PhaseReady}
}

func toBindingFolder(folder Folder) types.Folder {
	return types.Folder{
		Spec:     toBindingSpec(folder.Spec),
		ID:       folder.ID,
		Rev:      folder.Rev,
		Detached: folder.Detached,
	}
}

func toBindingSpec(spec Spec) types.FolderSpec {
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

func toBindingStyle(style Style) types.Style {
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

func toBindingState(state State) types.FolderState {
	switch state.Phase {
	case PhaseBusy:
		return types.FolderStateBusy(state.Detail)
	case PhaseFailed:
		return types.FolderStateFailed(state.Detail)
	}
	return types.FolderStateReady()
}
