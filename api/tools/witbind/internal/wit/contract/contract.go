package contract

import (
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/fault"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/ident"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

const witDuplicate = "declared twice"

type Contract struct {
	Root       *Package
	Packages   []*Package
	Interfaces []*model.Interface
	interfaces map[string]*model.Interface
	worlds     map[string]*World
}

func New(
	root *Package,
	deps []*Package,
) (
	loaded *Contract,
	err error,
) {
	loaded = &Contract{
		Root:       root,
		Packages:   append([]*Package{root}, deps...),
		interfaces: make(map[string]*model.Interface),
		worlds:     make(map[string]*World),
	}
	for _, pkg := range loaded.Packages {
		if err = loaded.index(pkg); err != nil {
			return nil, err
		}
	}
	return loaded, nil
}

func (c *Contract) index(pkg *Package) error {
	for _, iface := range pkg.Interfaces {
		if _, exists := c.interfaces[iface.ID]; exists {
			return &fault.ResolveError{Subject: iface.ID, Reason: witDuplicate}
		}
		c.interfaces[iface.ID] = iface
		c.Interfaces = append(c.Interfaces, iface)
	}
	for _, world := range pkg.Worlds {
		if _, exists := c.worlds[world.ID]; exists {
			return &fault.ResolveError{Subject: world.ID, Reason: witDuplicate}
		}
		c.worlds[world.ID] = world
	}
	return nil
}

func (c *Contract) Interface(id string) (
	*model.Interface,
	bool,
) {
	return witFind(c.interfaces, id)
}

func (c *Contract) World(id string) (
	*World,
	bool,
) {
	return witFind(c.worlds, id)
}

func witFind[T any](
	items map[string]T,
	id string,
) (
	found T,
	ok bool,
) {
	if exact, exists := items[id]; exists {
		return exact, true
	}
	matches := 0
	for key, item := range items {
		if strings.HasPrefix(key, id+ident.VersionSeparator) {
			found = item
			matches++
		}
	}
	return found, matches == 1
}
