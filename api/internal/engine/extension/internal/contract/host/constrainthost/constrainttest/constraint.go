package constrainttest

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/constrainthost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost/storagetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint/ruleset"
)

type ConstraintRig struct {
	Store   *memoryConstraints
	Folders *memoryFolders
	Cover   *fakeCover
	Imports constrainthost.Constraints
}

func NewCover(
	paths map[string]bool,
) *fakeCover {
	return &fakeCover{Paths: paths}
}

type fakeCover struct {
	Paths   map[string]bool
	Failure error
	Asked   []string
}

func (f *fakeCover) Covers(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
	path string,
) (
	covered bool,
	err error,
) {
	f.Asked = append(f.Asked, path)
	return f.Paths[path], f.Failure
}

type memoryConstraints struct {
	Rules map[string][]ruleset.Rule
}

func (m *memoryConstraints) Set(
	_ context.Context,
	extension string,
	folder string,
	rules []ruleset.Rule,
) error {
	m.Rules[extension+"/"+folder] = rules
	return nil
}

func (m *memoryConstraints) Clear(
	_ context.Context,
	extension string,
	folder string,
) error {
	delete(m.Rules, extension+"/"+folder)
	return nil
}

func NewFolders(
	owned []folder.Folder,
) *memoryFolders {
	return &memoryFolders{Owned: owned}
}

type memoryFolders struct {
	Owned   []folder.Folder
	Failure error
	Asked   []string
}

func (m *memoryFolders) List(
	_ context.Context,
	extension domain.ExtensionID,
	spaceID string,
) (
	[]folder.Folder,
	error,
) {
	m.Asked = append(m.Asked, extension.String()+"@"+spaceID)
	return m.Owned, m.Failure
}

func NewConstraintRig() (
	rig *ConstraintRig,
) {
	rig = &ConstraintRig{
		Store: &memoryConstraints{Rules: map[string][]ruleset.Rule{}},
		Folders: NewFolders([]folder.Folder{
			{ID: "wt-1", Path: "/home/u/.crowbar/spaces/s/git/feat"},
			{ID: "repo-1"},
		}),
		Cover: NewCover(map[string]bool{"/home/u/.crowbar/spaces/s/git/feat": true}),
	}
	rig.Imports = constrainthost.New(storagetest.Owner, constrainthost.Ports{Store: rig.Store, Folders: rig.Folders, Cover: rig.Cover})
	return rig
}
