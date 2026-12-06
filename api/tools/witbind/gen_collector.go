package witbind

import (
	"cmp"
	"fmt"
	"slices"
)

const (
	genOwnLifted      = "own handle in a position the host lifts"
	genBorrowLowered  = "borrow handle in a position the host lowers"
	genForeignHandle  = "resource %s is defined by another interface"
	genFlagsTooMany   = "flags %s has more than 32 labels"
	genMaxFlagsLabels = 32
)

type genCollector struct {
	entries map[string]*genEntry
	owner   *WitInterface
}

func newGenCollector() *genCollector {
	return &genCollector{entries: make(map[string]*genEntry)}
}

func (c *genCollector) collectInterface(
	iface *WitInterface,
	params genDirection,
	result genDirection,
) error {
	c.owner = iface
	for _, member := range genFuncsOf(iface) {
		if err := c.collectFunc(member, params, result); err != nil {
			return err
		}
	}
	return nil
}

func (c *genCollector) collectFunc(
	member genFunc,
	params genDirection,
	result genDirection,
) error {
	for _, param := range genParamTypes(member) {
		if err := c.add(param, params); err != nil {
			return err
		}
	}
	if member.Func.Result == nil {
		return nil
	}
	return c.add(member.Func.Result, result)
}

func (c *genCollector) add(
	t *WitType,
	dir genDirection,
) error {
	t = genResolve(t)
	entry := c.entry(t)
	if entry.has(dir) {
		return nil
	}
	entry.mark(dir)
	if err := c.check(t, dir); err != nil {
		return err
	}
	for _, child := range genChildren(t) {
		if err := c.add(child, dir); err != nil {
			return err
		}
	}
	return nil
}

func (c *genCollector) entry(t *WitType) (entry *genEntry) {
	key := genKey(t)
	if existing, found := c.entries[key]; found {
		return existing
	}
	entry = &genEntry{Type: t, Key: key, Go: genGoType(t)}
	c.entries[key] = entry
	return entry
}

func (c *genCollector) check(
	t *WitType,
	dir genDirection,
) error {
	subject := c.owner.ID
	switch {
	case t.Kind == WitKindOwn && dir == genLift:
		return &GenError{Subject: subject, Reason: genOwnLifted}
	case t.Kind == WitKindBorrow && dir == genLower:
		return &GenError{Subject: subject, Reason: genBorrowLowered}
	case t.Kind == WitKindFlags && len(t.Labels) > genMaxFlagsLabels:
		return &GenError{Subject: subject, Reason: fmt.Sprintf(genFlagsTooMany, t.Name)}
	case genIsHandle(t) && t.Elem.Interface != c.owner:
		return &GenError{Subject: subject, Reason: fmt.Sprintf(genForeignHandle, t.Elem.Name)}
	}
	return nil
}

func genIsHandle(t *WitType) bool {
	return t.Kind == WitKindOwn || t.Kind == WitKindBorrow
}

func (c *genCollector) sorted() (entries []*genEntry) {
	for _, entry := range c.entries {
		entries = append(entries, entry)
	}
	slices.SortFunc(entries, genCompareEntries)
	return entries
}

func genCompareEntries(
	left *genEntry,
	right *genEntry,
) int {
	return cmp.Compare(left.Key, right.Key)
}
