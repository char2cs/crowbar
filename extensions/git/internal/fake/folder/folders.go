package folder

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
)

const (
	folderIDPrefix  = "folder-"
	iconPrefix      = "image:"
	refSeparator    = "\x00"
	missingFolderOp = "no folder with key "
)

type Folders struct {
	faults      *fault.Faults
	root        string
	folders     map[string]Folder
	generations map[string]int
	allocations []Allocation
	ignores     map[string][]string
	icons       map[string][]byte
	issued      int
}

func NewFolders(
	faults *fault.Faults,
	root string,
) *Folders {
	return &Folders{
		faults:      faults,
		root:        root,
		folders:     map[string]Folder{},
		generations: map[string]int{},
		ignores:     map[string][]string{},
		icons:       map[string][]byte{},
	}
}

func (f *Folders) Upsert(
	spec FolderSpec,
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

func (f *Folders) Remove(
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

func (f *Folders) List(spaceID string) (
	listed []Folder,
	err error,
) {
	if err = f.faults.Trip(fault.CallFoldersList); err != nil {
		return nil, err
	}
	return f.inSpace(spaceID), nil
}

func (f *Folders) Find(
	spaceID string,
	key string,
) (
	folder Folder,
	found bool,
) {
	folder, found = f.folders[folderRef(spaceID, key)]
	return folder, found
}

func (f *Folders) AllocatePath(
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

func (f *Folders) Allocations() []Allocation {
	return slices.Clone(f.allocations)
}

func (f *Folders) PutIcon(image []byte) (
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

func (f *Folders) Icon(reference string) (
	image []byte,
	found bool,
) {
	image, found = f.icons[reference]
	return slices.Clone(image), found
}

func (f *Folders) SetIgnorePatterns(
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

func (f *Folders) IgnorePatterns(
	spaceID string,
	key string,
) []string {
	return slices.Clone(f.ignores[folderRef(spaceID, key)])
}

func (f *Folders) inSpace(spaceID string) (listed []Folder) {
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
