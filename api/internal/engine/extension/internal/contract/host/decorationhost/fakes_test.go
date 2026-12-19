package decorationhost_test

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/decorationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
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
	rig.Imports = decorationhost.New(Owner, decorationhost.Ports{
		Store: rig.Store,
		Folders: NewFolders([]folder.Folder{
			{ID: "repo-1", Path: "/src/crowbar"},
			{ID: "no-path"},
		}),
		Cover:  NewCover(paths),
		Panels: ownedPanels{"changes": true},
	})
	return rig
}

type ownedPanels map[string]bool

func (p ownedPanels) Owns(
	_ domain.ExtensionID,
	panel string,
) bool {
	return p[panel]
}

const SpaceID = "space-1"

const SpaceRoot = "/work"

func Ptr[T any](value T) *T { return &value }

func CallContext() context.Context {
	return bound.Bind(context.Background(), model.Context{SpaceID: "space-1", SpaceRoot: "/work", TraceID: "trace-1"})
}

const Owner domain.ExtensionID = "git"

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
