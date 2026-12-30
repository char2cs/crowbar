package registry

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/directory"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/enabled"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/profile"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

const (
	reasonOtherVer = "extension %s is already installed at another version"
	whatExtension  = "extension %s"
)

type holdings struct {
	declarations  directory.Declarations
	contributions enabled.Contributions
	records       record.Repository
	grants        grant.Approvals
	books         grant.Books
	catalog       contribution.Catalog
	tools         tool.Catalogue
	standing      profile.Reader
	writer        sync.Mutex
	brought       sync.Map
	unreadable    sync.Map
}

func newHoldings(
	records store.Backend[Record, extension.ID],
	grants store.Backend[Book, extension.ID],
	emitter signal.Emitter,
) (
	held *holdings,
) {
	repository := record.NewRepository(records, records, emitter, uuid.NewString)
	approvals := grant.New(grants, grants, emitter)
	declarations := directory.New()
	catalog := contribution.NewCatalog(declaredOrder(declarations))
	held = &holdings{
		declarations:  declarations,
		contributions: enabled.New(catalog),
		records:       repository,
		grants:        approvals,
		books:         grants,
		catalog:       catalog,
		tools:         tool.NewCatalogue(),
	}
	held.standing = profile.NewReader(held)
	return held
}

func declaredOrder(
	declarations directory.Declarations,
) func(a, b string) int {
	return func(
		a string,
		b string,
	) int {
		return declarations.Looking.Compare(extension.ID(a), extension.ID(b))
	}
}

func (r *holdings) Install(
	ctx context.Context,
	offered Candidate,
) error {
	outcome, err := r.records.Decide(ctx, offered)
	if err != nil {
		return err
	}
	if outcome == record.OutcomeAlreadyInstalled {
		return nil
	}
	if outcome != record.OutcomeInstall {
		return fault.Invalid{Reason: fmt.Sprintf(reasonOtherVer, offered.ID)}
	}
	return r.records.Put(ctx, record.New(offered))
}

func (r *holdings) Declare(
	ctx context.Context,
	offer Offer,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	if err := r.validate(offer); err != nil {
		return err
	}
	standing, err := r.standingOf(ctx, offer.ID)
	if err != nil {
		return err
	}
	if err = r.declarations.Registering.Add(offer, standing); err != nil {
		return err
	}
	r.unreadable.Delete(offer.ID)
	return nil
}

func (r *holdings) standingOf(
	ctx context.Context,
	id extension.ID,
) (
	standing record.Position,
	err error,
) {
	held, err := r.Find(ctx, id)
	if err != nil || held == nil {
		return record.Position{ID: id}, err
	}
	return held.Position(), nil
}

func (r *holdings) validate(
	offer Offer,
) error {
	if err := directory.ValidateRefs(offer); err != nil {
		return err
	}
	return contribution.Check(offer.Entry.Contributions)
}

func (r *holdings) Enable(
	ctx context.Context,
	id extension.ID,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	return r.serve(id, func() error {
		return r.records.Change(ctx, id, (*Record).Enable)
	})
}

func (r *holdings) serve(
	id extension.ID,
	switchOn func() error,
) error {
	held, ok := r.declarations.Looking.Lookup(id)
	if !ok {
		return fault.NotFound{What: fmt.Sprintf(whatExtension, id)}
	}
	if err := r.declarations.Looking.RequireFree(held.Offer); err != nil {
		return err
	}
	definitions, err := tool.Build(id.String(), held.Offer.Tools)
	if err != nil {
		return err
	}
	entry := held.Offer.Entry
	entry.ID = id.String()
	if err = r.catalog.Enable(entry); err != nil {
		return err
	}
	if err = switchOn(); err != nil {
		r.catalog.Disable(id.String())
		return err
	}
	r.tools.Set(id.String(), definitions)
	r.declarations.Activating.Activate(id)
	return nil
}

func (r *holdings) Disable(
	ctx context.Context,
	id extension.ID,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	if err := r.records.Change(ctx, id, (*Record).Disable); err != nil {
		return err
	}
	r.deactivate(id)
	r.unreadable.Delete(id)
	return nil
}

func (r *holdings) Withdraw(
	_ context.Context,
	id extension.ID,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	r.deactivate(id)
	return nil
}

func (r *holdings) deactivate(
	id extension.ID,
) {
	r.catalog.Disable(id.String())
	r.tools.Drop(id.String())
	r.declarations.Activating.Deactivate(id)
}

func (r *holdings) BeginRemoval(
	ctx context.Context,
	id extension.ID,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	if _, brought := r.brought.Load(id); brought {
		return record.Bundled{ID: id}
	}
	return r.records.Change(ctx, id, (*Record).BeginUninstall)
}

func (r *holdings) Remove(
	ctx context.Context,
	id extension.ID,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	if err := r.records.Remove(ctx, id); err != nil {
		return err
	}
	r.catalog.Disable(id.String())
	r.tools.Drop(id.String())
	r.declarations.Registering.Forget(id)
	r.unreadable.Delete(id)
	return nil
}

func (r *holdings) Redeclare(
	ctx context.Context,
	offer Offer,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	if err := r.validate(offer); err != nil {
		return err
	}
	standing, err := r.standingOf(ctx, offer.ID)
	if err != nil {
		return err
	}
	r.unreadable.Delete(offer.ID)
	held, found := r.declarations.Looking.Lookup(offer.ID)
	if !found || !held.Available {
		r.declarations.Registering.Hold(offer, standing)
		return nil
	}
	if err := r.declarations.Looking.RequireFree(offer); err != nil {
		return err
	}
	definitions, err := tool.Build(offer.ID.String(), offer.Tools)
	if err != nil {
		return err
	}
	entry := offer.Entry
	entry.ID = offer.ID.String()
	if err = r.catalog.Enable(entry); err != nil {
		return err
	}
	r.tools.Set(offer.ID.String(), definitions)
	r.declarations.Activating.Serve(offer, standing)
	return nil
}

func (r *holdings) Route(
	requested string,
) (
	Provision,
	error,
) {
	return r.declarations.Routing.Route(requested)
}

func (r *holdings) Settings(
	id extension.ID,
) []Setting {
	return r.declarations.Reading.Settings(id)
}

func (r *holdings) Uses(
	id extension.ID,
) []string {
	return r.declarations.Reading.Uses(id)
}

func (r *holdings) Entry(
	id extension.ID,
) (
	entry Entry,
	declared bool,
) {
	return r.declarations.Reading.Entry(id)
}

func (r *holdings) Display(
	id extension.ID,
) (
	name string,
	active bool,
) {
	return r.declarations.Showing.Display(id)
}

func (r *holdings) On(
	id extension.ID,
) bool {
	return r.declarations.Showing.On(id)
}

func (r *holdings) Installed() []extension.ID {
	return r.declarations.Looking.Installed()
}

func (r *holdings) FolderOwners() []FolderOwner {
	return r.declarations.Routing.FolderOwners()
}

func (r *holdings) Template(
	id extension.ID,
	name string,
) (
	command launch.Command,
	declared bool,
) {
	return r.declarations.Viewing.Template(id, name)
}

func (r *holdings) OwnsPanel(
	id extension.ID,
	panel string,
) bool {
	return r.declarations.Viewing.OwnsPanel(id, panel)
}

func (r *holdings) Draws(
	id extension.ID,
	surface string,
) bool {
	return r.declarations.Viewing.Draws(id, surface)
}

func (r *holdings) Names(
	id extension.ID,
	name string,
) bool {
	return r.declarations.Viewing.Names(id, name)
}

func (r *holdings) Constrains(
	id extension.ID,
	op string,
) bool {
	return r.declarations.Viewing.Constrains(id, op)
}

func (r *holdings) Takes(
	id extension.ID,
	name string,
) bool {
	return r.declarations.Viewing.Takes(id, name)
}

func (r *holdings) EventSchema(
	id extension.ID,
	name string,
) (
	schema json.RawMessage,
	declared bool,
) {
	return r.declarations.Viewing.EventSchema(id, name)
}

func (r *holdings) RenameAction(
	owner extension.ID,
) (
	action string,
	declared bool,
) {
	return r.contributions.RenameAction(owner)
}

func (r *holdings) RetryAction(
	owner extension.ID,
) (
	action string,
	declared bool,
) {
	return r.contributions.RetryAction(owner)
}

func (r *holdings) HeldAction(
	owner extension.ID,
	action string,
) bool {
	return r.contributions.HeldAction(owner, action)
}

func (r *holdings) DeclaresFooter(
	ctx context.Context,
	owner extension.ID,
) (
	declared bool,
	err error,
) {
	return r.contributions.DeclaresFooter(ctx, owner)
}

func (r *holdings) Footers(
	ctx context.Context,
) (
	footers []extension.ID,
	err error,
) {
	return r.contributions.Footers(ctx)
}

func (r *holdings) DeclaresSubmit(
	ctx context.Context,
	owner extension.ID,
	submit string,
) (
	declared bool,
	err error,
) {
	return r.contributions.DeclaresSubmit(ctx, owner, submit)
}

func (r *holdings) Subscribing() (
	subscribing []extension.ID,
) {
	return r.contributions.Subscribing()
}

func (r *holdings) Subscribes(
	ctx context.Context,
	id extension.ID,
	name event.Name,
) (
	subscribed bool,
	err error,
) {
	return r.contributions.Subscribes(ctx, id, name)
}

func (r *holdings) WatchIgnore(
	owner string,
) (
	globs []string,
	subscribed bool,
) {
	return r.contributions.WatchIgnore(owner)
}

func (r *holdings) NeverAskedSecrets(
	ctx context.Context,
	id extension.ID,
) (
	never bool,
	err error,
) {
	return grant.NeverAskedSecrets(ctx, r.books, id)
}
