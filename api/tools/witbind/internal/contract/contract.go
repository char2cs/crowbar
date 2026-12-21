package contract

import (
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/ident"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
)

const witDuplicate = "declared twice"

type Contract struct {
	Root       *model.Package
	Packages   []*model.Package
	Interfaces []*model.Interface
	interfaces map[string]*model.Interface
	worlds     map[string]*model.World
}

func New(
	root *model.Package,
	deps []*model.Package,
) (
	contract *Contract,
	err error,
) {
	contract = &Contract{
		Root:       root,
		Packages:   append([]*model.Package{root}, deps...),
		interfaces: make(map[string]*model.Interface),
		worlds:     make(map[string]*model.World),
	}
	for _, pkg := range contract.Packages {
		if err = contract.index(pkg); err != nil {
			return nil, err
		}
	}
	return contract, nil
}

func (c *Contract) index(pkg *model.Package) error {
	for _, iface := range pkg.Interfaces {
		if _, exists := c.interfaces[iface.ID]; exists {
			return &ResolveError{Subject: iface.ID, Reason: witDuplicate}
		}
		c.interfaces[iface.ID] = iface
		c.Interfaces = append(c.Interfaces, iface)
	}
	for _, world := range pkg.Worlds {
		if _, exists := c.worlds[world.ID]; exists {
			return &ResolveError{Subject: world.ID, Reason: witDuplicate}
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
	*model.World,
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
