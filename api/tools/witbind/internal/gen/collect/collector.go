package collect

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/callable"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/entry"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/gotype"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/spec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

const (
	genOwnLifted      = "own handle in a position the host lifts"
	genBorrowLowered  = "borrow handle in a position the host lowers"
	genForeignHandle  = "resource %s is defined by another interface"
	genFlagsTooMany   = "flags %s has more than 32 labels"
	genMaxFlagsLabels = 32
)

type Collector struct {
	entries map[string]*entry.Entry
	owner   *model.Interface
}

func New() *Collector {
	return &Collector{entries: make(map[string]*entry.Entry)}
}

func (c *Collector) CollectInterface(
	iface *model.Interface,
	params entry.Direction,
	result entry.Direction,
) error {
	c.owner = iface
	for _, member := range callable.FuncsOf(iface) {
		if err := c.collectFunc(member, params, result); err != nil {
			return err
		}
	}
	return nil
}

func (c *Collector) collectFunc(
	member callable.Func,
	params entry.Direction,
	result entry.Direction,
) error {
	for _, param := range callable.ParamTypes(member) {
		if err := c.add(param, params); err != nil {
			return err
		}
	}
	if member.Func.Result == nil {
		return nil
	}
	return c.add(member.Func.Result, result)
}

func (c *Collector) add(
	t *model.Type,
	dir entry.Direction,
) error {
	t = gotype.Resolve(t)
	item := c.entry(t)
	if item.Has(dir) {
		return nil
	}
	item.Mark(dir)
	if err := c.check(t, dir); err != nil {
		return err
	}
	for _, child := range gotype.Children(t) {
		if err := c.add(child, dir); err != nil {
			return err
		}
	}
	return nil
}

func (c *Collector) entry(t *model.Type) (item *entry.Entry) {
	key := gotype.Key(t)
	if existing, found := c.entries[key]; found {
		return existing
	}
	item = &entry.Entry{Type: t, Key: key, Go: gotype.GoType(t)}
	c.entries[key] = item
	return item
}

func (c *Collector) check(
	t *model.Type,
	dir entry.Direction,
) error {
	subject := c.owner.ID
	switch {
	case t.Kind == kind.Own && dir == entry.Lift:
		return &spec.Error{Subject: subject, Reason: genOwnLifted}
	case t.Kind == kind.Borrow && dir == entry.Lower:
		return &spec.Error{Subject: subject, Reason: genBorrowLowered}
	case t.Kind == kind.Flags && len(t.Labels) > genMaxFlagsLabels:
		return &spec.Error{Subject: subject, Reason: fmt.Sprintf(genFlagsTooMany, t.Name)}
	case genIsHandle(t) && t.Elem.Interface != c.owner:
		return &spec.Error{Subject: subject, Reason: fmt.Sprintf(genForeignHandle, t.Elem.Name)}
	}
	return nil
}

func genIsHandle(t *model.Type) bool {
	return t.Kind == kind.Own || t.Kind == kind.Borrow
}

func (c *Collector) Sorted() (entries []*entry.Entry) {
	for _, item := range c.entries {
		entries = append(entries, item)
	}
	slices.SortFunc(entries, genCompareEntries)
	return entries
}

func genCompareEntries(
	left *entry.Entry,
	right *entry.Entry,
) int {
	return cmp.Compare(left.Key, right.Key)
}
