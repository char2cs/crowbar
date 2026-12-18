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
	Store   *MemoryConstraints
	Folders *MemoryFolders
	Cover   *FakeCover
	Imports *constrainthost.Constraints
}

type FakeCover struct {
	Paths   map[string]bool
	Failure error
	Asked   []string
}

func (f *FakeCover) Covers(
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

type MemoryConstraints struct {
	Rules map[string][]ruleset.Rule
}

func (m *MemoryConstraints) Set(
	_ context.Context,
	extension string,
	folder string,
	rules []ruleset.Rule,
) error {
	m.Rules[extension+"/"+folder] = rules
	return nil
}

func (m *MemoryConstraints) Clear(
	_ context.Context,
	extension string,
	folder string,
) error {
	delete(m.Rules, extension+"/"+folder)
	return nil
}

type MemoryFolders struct {
	Owned   []folder.Folder
	Failure error
	Asked   []string
}

func (m *MemoryFolders) List(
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
		Store: &MemoryConstraints{Rules: map[string][]ruleset.Rule{}},
		Folders: &MemoryFolders{Owned: []folder.Folder{
			{ID: "wt-1", Path: "/home/u/.crowbar/spaces/s/git/feat"},
			{ID: "repo-1"},
		}},
		Cover: &FakeCover{Paths: map[string]bool{"/home/u/.crowbar/spaces/s/git/feat": true}},
	}
	rig.Imports = constrainthost.New(storagetest.Owner, constrainthost.Ports{Store: rig.Store, Folders: rig.Folders, Cover: rig.Cover})
	return rig
}
