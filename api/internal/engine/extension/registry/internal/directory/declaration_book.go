package directory

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

const reasonEnabled = "extension %s is enabled"

type declarationBook struct {
	mu       sync.RWMutex
	declared map[domainextension.ID]Declaration
}

func newBook() *declarationBook {
	return &declarationBook{declared: make(map[domainextension.ID]Declaration)}
}

func (d *declarationBook) Lookup(
	id domainextension.ID,
) (
	held Declaration,
	ok bool,
) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	held, ok = d.declared[id]
	return held, ok
}

func (d *declarationBook) Add(
	offer contribution.Offer,
	standing record.Position,
) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.declared[offer.ID].Available {
		return fault.Invalid{Reason: fmt.Sprintf(reasonEnabled, offer.ID)}
	}
	d.declared[offer.ID] = Declaration{Offer: offer, Sequence: standing.Sequence, Bundled: standing.Bundled}
	return nil
}

func (d *declarationBook) Hold(
	offer contribution.Offer,
	standing record.Position,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.declared[offer.ID] = Declaration{Offer: offer, Sequence: standing.Sequence, Bundled: standing.Bundled}
}

func (d *declarationBook) Serve(
	offer contribution.Offer,
	standing record.Position,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.declared[offer.ID] = Declaration{Offer: offer, Available: true, Sequence: standing.Sequence, Bundled: standing.Bundled}
}

func (d *declarationBook) Activate(
	id domainextension.ID,
) {
	d.amend(id, func(held Declaration) Declaration {
		held.Available = true
		return held
	})
}

func (d *declarationBook) Deactivate(
	id domainextension.ID,
) {
	d.amend(id, func(held Declaration) Declaration {
		held.Available = false
		return held
	})
}

func (d *declarationBook) amend(
	id domainextension.ID,
	change func(Declaration) Declaration,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	held, ok := d.declared[id]
	if !ok {
		return
	}
	d.declared[id] = change(held)
}

func (d *declarationBook) Forget(
	id domainextension.ID,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.declared, id)
}

func (d *declarationBook) Installed() []domainextension.ID {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return slices.SortedFunc(maps.Keys(d.declared), d.compare)
}

func (d *declarationBook) Compare(
	a domainextension.ID,
	b domainextension.ID,
) int {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.compare(a, b)
}

func (d *declarationBook) compare(
	a domainextension.ID,
	b domainextension.ID,
) int {
	return d.position(a).Compare(d.position(b))
}

func (d *declarationBook) position(
	id domainextension.ID,
) record.Position {
	held := d.declared[id]
	return record.Position{ID: id, Sequence: held.Sequence, Bundled: held.Bundled}
}

func (d *declarationBook) Template(
	id domainextension.ID,
	name string,
) (
	command launch.Command,
	declared bool,
) {
	held, _ := d.Lookup(id)
	template, declared := held.Offer.Templates[name]
	if !declared {
		return launch.Command{}, false
	}
	return launch.Command{
		Program:     template.Program,
		DenyArgs:    slices.Clone(template.DenyArgs),
		AllowConfig: slices.Clone(template.AllowConfig),
		Env:         slices.Clone(template.Env),
	}, true
}

func (d *declarationBook) OwnsPanel(
	id domainextension.ID,
	panel string,
) bool {
	held, _ := d.Lookup(id)
	return slices.Contains(panelIDs(held.Offer.Entry.Contributions), panel)
}

func (d *declarationBook) Draws(
	id domainextension.ID,
	surface string,
) bool {
	held, _ := d.Lookup(id)
	return slices.Contains(held.Offer.Entry.Contributions.Decorations, surface)
}

func (d *declarationBook) Names(
	id domainextension.ID,
	name string,
) bool {
	held, _ := d.Lookup(id)
	return slices.Contains(contribution.DeclaredIDs(held.Offer.Entry.Contributions), name)
}

func (d *declarationBook) Constrains(
	id domainextension.ID,
	op string,
) bool {
	held, _ := d.Lookup(id)
	return slices.Contains(held.Offer.Entry.Contributions.Constraints, op)
}

func (d *declarationBook) Takes(
	id domainextension.ID,
	name string,
) bool {
	held, _ := d.Lookup(id)
	declared := held.Offer.Entry.Contributions
	if event.Name(name).IsEngine() {
		return slices.Contains(declared.Events.Subscribe, name)
	}
	return slices.ContainsFunc(declared.Schedule, func(entry contribution.ScheduleEntry) bool {
		return event.TimerName(entry.ID).String() == name
	})
}

func panelIDs(
	declared contribution.Set,
) (
	ids []string,
) {
	for _, item := range declared.Views {
		ids = append(ids, item.ID)
	}
	for _, item := range declared.IDETabs {
		ids = append(ids, item.ID)
	}
	for _, item := range declared.Sidebars {
		ids = append(ids, item.ID)
	}
	return ids
}

func (d *declarationBook) EventSchema(
	id domainextension.ID,
	name string,
) (
	schema json.RawMessage,
	declared bool,
) {
	held, _ := d.Lookup(id)
	events := slices.Clone(held.Offer.Emits)
	for _, provided := range held.Offer.Provides {
		events = append(events, provided.Events...)
	}
	index := slices.IndexFunc(events, func(item contribution.Event) bool { return item.Name == name })
	if index < 0 {
		return nil, false
	}
	return slices.Clone(events[index].Schema), true
}

func (d *declarationBook) Entry(
	id domainextension.ID,
) (
	entry contribution.Entry,
	declared bool,
) {
	held, declared := d.Lookup(id)
	if !declared {
		return contribution.Entry{}, false
	}
	return held.Offer.Entry, true
}

func (d *declarationBook) Settings(
	id domainextension.ID,
) []contribution.Setting {
	held, _ := d.Lookup(id)
	return slices.Clone(held.Offer.Entry.Contributions.Settings)
}

func (d *declarationBook) Uses(
	id domainextension.ID,
) []string {
	held, _ := d.Lookup(id)
	return slices.Clone(held.Offer.Uses)
}

func (d *declarationBook) Display(
	id domainextension.ID,
) (
	name string,
	enabled bool,
) {
	held, _ := d.Lookup(id)
	return held.Offer.Entry.Name, held.Available
}

func (d *declarationBook) On(
	id domainextension.ID,
) bool {
	held, declared := d.Lookup(id)
	return declared && held.Available
}

func New() Declarations {
	held := newBook()
	return Declarations{Registering: held, Activating: held, Looking: held, Routing: held, Viewing: held, Reading: held, Showing: held}
}
