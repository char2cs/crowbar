package decorationtest

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/constrainthost/constrainttest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/decorationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost/storagetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

type DecorationRig struct {
	Store   *MemoryDecorations
	Folders *constrainttest.MemoryFolders
	Cover   *constrainttest.FakeCover
	Imports *decorationhost.Decorations
}

type MemoryDecorations struct {
	Items   map[subject.Key][]facet.Item
	Failure error
}

func (m *MemoryDecorations) Get(
	_ context.Context,
	key subject.Key,
) (
	[]facet.Item,
	error,
) {
	return m.Items[key], m.Failure
}

func (m *MemoryDecorations) Set(
	_ context.Context,
	key subject.Key,
	items []facet.Item,
) error {
	m.Items[key] = items
	return m.Failure
}

func (m *MemoryDecorations) Clear(
	_ context.Context,
	key subject.Key,
) error {
	delete(m.Items, key)
	return m.Failure
}

func NewDecorationRig() (
	rig *DecorationRig,
) {
	rig = &DecorationRig{
		Store: &MemoryDecorations{Items: map[subject.Key][]facet.Item{}},
		Folders: &constrainttest.MemoryFolders{Owned: []folder.Folder{
			{ID: "repo-1", Path: "/src/crowbar"},
			{ID: "no-path"},
		}},
		Cover: &constrainttest.FakeCover{Paths: map[string]bool{"/src/crowbar": true}},
	}
	rig.Imports = decorationhost.New(storagetest.Owner, decorationhost.Ports{
		Store:   rig.Store,
		Folders: rig.Folders,
		Cover:   rig.Cover,
		Panels:  OwnedPanels{"changes": true},
	})
	return rig
}

type OwnedPanels map[string]bool

func (p OwnedPanels) Owns(
	_ domain.ExtensionID,
	panel string,
) bool {
	return p[panel]
}
