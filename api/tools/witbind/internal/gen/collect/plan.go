package collect

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/function"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/spec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/typing"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

const (
	genOwnLifted      = "own handle in a position the host lifts"
	genBorrowLowered  = "borrow handle in a position the host lowers"
	genForeignHandle  = "resource %s is defined by another interface"
	genFlagsTooMany   = "flags %s has more than 32 labels"
	genMaxFlagsLabels = 32
)

type Plan struct {
	entries  map[string]*Entry
	Owner    *model.Interface
	Qual     typing.Qual
	required *Requirements
}

func NewPlan(
	owner *model.Interface,
	required *Requirements,
) *Plan {
	return &Plan{
		entries:  make(map[string]*Entry),
		Owner:    owner,
		Qual:     typing.Qual{Owner: owner},
		required: required,
	}
}

func (c *Plan) CollectInterface(
	iface *model.Interface,
	params Direction,
	result Direction,
) error {
	for _, member := range function.FuncsOf(iface) {
		if err := c.collectFunc(member, params, result); err != nil {
			return err
		}
	}
	return nil
}

func (c *Plan) collectFunc(
	member function.Func,
	params Direction,
	result Direction,
) error {
	for _, param := range function.ParamTypes(member) {
		if err := c.Add(param, params); err != nil {
			return err
		}
	}
	if member.Func.Result == nil {
		return nil
	}
	return c.Add(member.Func.Result, result)
}

func (c *Plan) Add(
	t *model.Type,
	dir Direction,
) error {
	t = typing.Resolve(t)
	entry := c.entry(t)
	if entry.has(dir) {
		return nil
	}
	entry.mark(dir)
	if err := c.check(t, dir); err != nil {
		return err
	}
	if typing.IsForeign(t, c.Owner) {
		entry.Foreign = true
		c.required.add(t, dir)
		return nil
	}
	for _, child := range typing.Children(t) {
		if err := c.Add(child, dir); err != nil {
			return err
		}
	}
	return nil
}

func (c *Plan) entry(t *model.Type) (entry *Entry) {
	key := typing.Key(t)
	if existing, found := c.entries[key]; found {
		return existing
	}
	entry = &Entry{Type: t, Key: key, Go: typing.GoType(c.Qual, t)}
	c.entries[key] = entry
	return entry
}

func (c *Plan) check(
	t *model.Type,
	dir Direction,
) error {
	subject := c.Owner.ID
	switch {
	case t.Kind == kind.Own && dir == Lift:
		return &spec.Error{Subject: subject, Reason: genOwnLifted}
	case t.Kind == kind.Borrow && dir == Lower:
		return &spec.Error{Subject: subject, Reason: genBorrowLowered}
	case t.Kind == kind.Flags && len(t.Labels) > genMaxFlagsLabels:
		return &spec.Error{Subject: subject, Reason: fmt.Sprintf(genFlagsTooMany, t.Name)}
	case genIsHandle(t) && t.Elem.Interface != c.Owner:
		return &spec.Error{Subject: subject, Reason: fmt.Sprintf(genForeignHandle, t.Elem.Name)}
	}
	return nil
}

func genIsHandle(t *model.Type) bool {
	return t.Kind == kind.Own || t.Kind == kind.Borrow
}

func (c *Plan) Sorted() (entries []*Entry) {
	for _, entry := range c.entries {
		entries = append(entries, entry)
	}
	slices.SortFunc(entries, genCompareEntries)
	return entries
}

func genCompareEntries(
	left *Entry,
	right *Entry,
) int {
	return cmp.Compare(left.Key, right.Key)
}
