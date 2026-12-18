package registry

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/directory"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/enabled"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/standing"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

const (
	reasonOtherVer = "extension %s is already installed at another version"
	whatExtension  = "extension %s"
)

type Store interface {
	store.Store[Record, domain.ExtensionID]
	store.StoreAtomic[Record, domain.ExtensionID]
}

type GrantStore interface {
	store.Store[Book, domain.ExtensionID]
	store.StoreAtomic[Book, domain.ExtensionID]
}

type Registry struct {
	*directory.Directory
	*enabled.Enabled
	records  *record.Repository
	grants   *grant.Approvals
	catalog  *contribution.Catalog
	tools    *tool.Catalogue
	standing *standing.Reader
	writer   sync.Mutex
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
		Directory: declarations,
		Enabled:   enabled.New(catalog),
		records:   repository,
		grants:    approvals,
		catalog:   catalog,
		tools:     tool.NewCatalogue(),
		standing:  standing.NewReader(repository, approvals, declarations),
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
		return model.Invalid{Reason: fmt.Sprintf(reasonOtherVer, offered.ID)}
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
	return r.Add(offer)
}

func (r *Registry) validate(
	offer Offer,
) error {
	if err := r.ValidateRefs(offer); err != nil {
		return err
	}
	return contribution.Check(offer.Entry.Contributions)
}

func (r *Registry) Enable(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	held, ok := r.Lookup(id)
	if !ok {
		return model.NotFound{What: fmt.Sprintf(whatExtension, id)}
	}
	if err := r.RequireFree(held.Offer); err != nil {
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
	r.Activate(id)
	return nil
}

func (r *Registry) Disable(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	if err := r.records.Change(ctx, id, (*Record).Disable); err != nil {
		return err
	}
	r.catalog.Disable(id.String())
	r.tools.Drop(id.String())
	r.Deactivate(id)
	return nil
}

func (r *Registry) BeginRemoval(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	return r.records.Change(ctx, id, (*Record).BeginUninstall)
}

func (r *Registry) Remove(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	if err := r.records.Remove(ctx, id); err != nil {
		return err
	}
	r.catalog.Disable(id.String())
	r.tools.Drop(id.String())
	r.Forget(id)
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
	held, found := r.Lookup(offer.ID)
	if !found || !held.Available {
		r.Hold(offer)
		return nil
	}
	if err := r.RequireFree(offer); err != nil {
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
	r.Serve(offer)
	return nil
}
