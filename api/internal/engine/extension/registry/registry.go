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
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/directory"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/enabled"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/exit"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/standing"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

const (
	reasonOtherVer = "extension %s is already installed at another version"
	whatExtension  = "extension %s"
)

type Registry struct {
	declarations  *directory.Declarations
	contributions *enabled.Contributions
	records       *record.Repository
	grants        *grant.Approvals
	catalog       *contribution.Catalog
	tools         *tool.Catalogue
	standing      *standing.Reader
	writer        sync.Mutex
}

func New(
	records Store,
	grants GrantStore,
	emitter signal.Emitter,
) *Registry {
	repository := record.NewRepository(records, records, emitter, uuid.NewString)
	approvals := grant.New(grants, grants)
	catalog := contribution.NewCatalog()
	declarations := directory.New()
	return &Registry{
		declarations:  declarations,
		contributions: enabled.New(catalog),
		records:       repository,
		grants:        approvals,
		catalog:       catalog,
		tools:         tool.NewCatalogue(),
		standing:      standing.NewReader(repository, approvals, declarations),
	}
}

func (r *Registry) Install(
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

func (r *Registry) Declare(
	offer Offer,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	if err := r.validate(offer); err != nil {
		return err
	}
	return r.declarations.Add(offer)
}

func (r *Registry) validate(
	offer Offer,
) error {
	if err := directory.ValidateRefs(offer); err != nil {
		return err
	}
	return contribution.Check(offer.Entry.Contributions)
}

func (r *Registry) Enable(
	ctx context.Context,
	id extension.ID,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	held, ok := r.declarations.Lookup(id)
	if !ok {
		return fault.NotFound{What: fmt.Sprintf(whatExtension, id)}
	}
	if err := r.declarations.RequireFree(held.Offer); err != nil {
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
	if err = r.records.Change(ctx, id, (*Record).Enable); err != nil {
		r.catalog.Disable(id.String())
		return err
	}
	r.tools.Set(id.String(), definitions)
	r.declarations.Activate(id)
	return nil
}

func (r *Registry) Disable(
	ctx context.Context,
	id extension.ID,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	if err := r.records.Change(ctx, id, (*Record).Disable); err != nil {
		return err
	}
	r.catalog.Disable(id.String())
	r.tools.Drop(id.String())
	r.declarations.Deactivate(id)
	return nil
}

func (r *Registry) BeginRemoval(
	ctx context.Context,
	id extension.ID,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	return r.records.Change(ctx, id, (*Record).BeginUninstall)
}

func (r *Registry) Remove(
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
	r.declarations.Forget(id)
	return nil
}

func (r *Registry) Redeclare(
	offer Offer,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	if err := r.validate(offer); err != nil {
		return err
	}
	held, found := r.declarations.Lookup(offer.ID)
	if !found || !held.Available {
		r.declarations.Hold(offer)
		return nil
	}
	if err := r.declarations.RequireFree(offer); err != nil {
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
	r.declarations.Serve(offer)
	return nil
}

func (r *Registry) Route(
	requested string,
) (
	Provision,
	error,
) {
	return r.declarations.Route(requested)
}

func (r *Registry) Settings(
	id extension.ID,
) []Setting {
	return r.declarations.Settings(id)
}

func (r *Registry) Uses(
	id extension.ID,
) []string {
	return r.declarations.Uses(id)
}

func (r *Registry) Entry(
	id extension.ID,
) (
	entry Entry,
	declared bool,
) {
	return r.declarations.Entry(id)
}

func (r *Registry) Display(
	id extension.ID,
) (
	name string,
	enabled bool,
) {
	return r.declarations.Display(id)
}

func (r *Registry) On(
	id extension.ID,
) bool {
	return r.declarations.On(id)
}

func (r *Registry) Installed() []extension.ID {
	return r.declarations.Installed()
}

func (r *Registry) FolderOwners() []FolderOwner {
	return r.declarations.FolderOwners()
}

func (r *Registry) Template(
	id extension.ID,
	name string,
) (
	command launch.Command,
	declared bool,
) {
	return r.declarations.Template(id, name)
}

func (r *Registry) OwnsPanel(
	id extension.ID,
	panel string,
) bool {
	return r.declarations.OwnsPanel(id, panel)
}

func (r *Registry) EventSchema(
	id extension.ID,
	name string,
) (
	schema json.RawMessage,
	declared bool,
) {
	return r.declarations.EventSchema(id, name)
}

func (r *Registry) RenameAction(
	owner extension.ID,
) (
	action string,
	declared bool,
) {
	return r.contributions.RenameAction(owner)
}

func (r *Registry) RetryAction(
	owner extension.ID,
) (
	action string,
	declared bool,
) {
	return r.contributions.RetryAction(owner)
}

func (r *Registry) HeldAction(
	owner extension.ID,
	action string,
) bool {
	return r.contributions.HeldAction(owner, action)
}

func (r *Registry) DeclaresFooter(
	ctx context.Context,
	extension extension.ID,
) (
	declared bool,
	err error,
) {
	return r.contributions.DeclaresFooter(ctx, extension)
}

func (r *Registry) Footers(
	ctx context.Context,
) (
	footers []extension.ID,
	err error,
) {
	return r.contributions.Footers(ctx)
}

func (r *Registry) DeclaresSubmit(
	ctx context.Context,
	extension extension.ID,
	submit string,
) (
	declared bool,
	err error,
) {
	return r.contributions.DeclaresSubmit(ctx, extension, submit)
}

func (r *Registry) Subscribing() (
	subscribing []extension.ID,
) {
	return r.contributions.Subscribing()
}

func (r *Registry) Subscribes(
	ctx context.Context,
	id extension.ID,
	name event.Name,
) (
	subscribed bool,
	err error,
) {
	return r.contributions.Subscribes(ctx, id, name)
}

func (r *Registry) WatchIgnore(
	owner string,
) (
	globs []string,
	subscribed bool,
) {
	return r.contributions.WatchIgnore(owner)
}

func ProcessCapability(
	name string,
) Capability {
	return grant.Process(name)
}

func NetCapability(
	host string,
) Capability {
	return grant.Net(host)
}

func UseCapability(
	iface string,
) Capability {
	return grant.Use(iface)
}

func NewReader(
	packages Package,
) *Reader {
	return contribution.NewReader(packages)
}

func Decode(
	data []byte,
) (
	unpack.Spec,
	error,
) {
	return contribution.Decode(data)
}

func ExitOf(
	message string,
) int {
	return exit.Of(message)
}

func NewBootOwners(
	registry *Registry,
) *BootOwners {
	return standing.NewBootOwners(registry.standing)
}

func NewCallDirectory(
	registry *Registry,
) *CallDirectory {
	return standing.NewCallDirectory(registry.standing)
}

func NewRecordList(
	registry *Registry,
) *RecordList {
	return standing.NewRecordList(registry)
}

func NewToolServers(
	registry *Registry,
) *ToolServers {
	return standing.NewToolServers(registry, registry.declarations, registry.grants, registry.tools)
}
