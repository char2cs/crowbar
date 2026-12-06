package witbind

import "strings"

const witDuplicate = "declared twice"

type WitContract struct {
	Root       *WitPackage
	Packages   []*WitPackage
	Interfaces []*WitInterface
	interfaces map[string]*WitInterface
	worlds     map[string]*WitWorld
}

func newWitContract(
	root *WitPackage,
	deps []*WitPackage,
) (
	contract *WitContract,
	err error,
) {
	contract = &WitContract{
		Root:       root,
		Packages:   append([]*WitPackage{root}, deps...),
		interfaces: make(map[string]*WitInterface),
		worlds:     make(map[string]*WitWorld),
	}
	for _, pkg := range contract.Packages {
		if err = contract.index(pkg); err != nil {
			return nil, err
		}
	}
	return contract, nil
}

func (c *WitContract) index(pkg *WitPackage) error {
	for _, iface := range pkg.Interfaces {
		if _, exists := c.interfaces[iface.ID]; exists {
			return &WitResolveError{Subject: iface.ID, Reason: witDuplicate}
		}
		c.interfaces[iface.ID] = iface
		c.Interfaces = append(c.Interfaces, iface)
	}
	for _, world := range pkg.Worlds {
		if _, exists := c.worlds[world.ID]; exists {
			return &WitResolveError{Subject: world.ID, Reason: witDuplicate}
		}
		c.worlds[world.ID] = world
	}
	return nil
}

func (c *WitContract) Interface(id string) (
	*WitInterface,
	bool,
) {
	return witFind(c.interfaces, id)
}

func (c *WitContract) World(id string) (
	*WitWorld,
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
		if strings.HasPrefix(key, id+witVersionSeparator) {
			found = item
			matches++
		}
	}
	return found, matches == 1
}
