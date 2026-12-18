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

type decorationRig struct {
	Store   *memoryDecorations
	Paths   map[string]bool
	Imports decorationhost.Decorations
}

type memoryDecorations struct {
	Items   map[subject.Key][]facet.Item
	Failure error
}

func (m *memoryDecorations) Get(
	_ context.Context,
	key subject.Key,
) (
	[]facet.Item,
	error,
) {
	return m.Items[key], m.Failure
}

func (m *memoryDecorations) Set(
	_ context.Context,
	key subject.Key,
	items []facet.Item,
) error {
	m.Items[key] = items
	return m.Failure
}

func (m *memoryDecorations) Clear(
	_ context.Context,
	key subject.Key,
) error {
	delete(m.Items, key)
	return m.Failure
}

func NewDecorationRig() (
	rig *decorationRig,
) {
	paths := map[string]bool{"/src/crowbar": true}
	rig = &decorationRig{
		Store: &memoryDecorations{Items: map[subject.Key][]facet.Item{}},
		Paths: paths,
	}
	rig.Imports = decorationhost.New(storagetest.Owner, decorationhost.Ports{
		Store: rig.Store,
		Folders: constrainttest.NewFolders([]folder.Folder{
			{ID: "repo-1", Path: "/src/crowbar"},
			{ID: "no-path"},
		}),
		Cover:  constrainttest.NewCover(paths),
		Panels: OwnedPanels{"changes": true},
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
