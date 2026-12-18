package registry

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

const (
	versionSeparator = "@"
	majorSeparator   = "."
	reasonRef        = "interface %q must be <name>@<major>.<minor>.<patch>"
	reasonOtherVer   = "extension %s is already installed at another version"
	reasonEnabled    = "extension %s is enabled"
	reasonOff        = "%s is off"
	reasonTaken      = "%s%s%s is served by %s; disable it first"
	whatExtension    = "extension %s"
	whatInterface    = "interface %s"
)

type Registry struct {
	records  *record.Repository
	grants   *grant.Approvals
	catalog  *contribution.Catalog
	tools    *tool.Catalogue
	writer   sync.Mutex
	mu       sync.RWMutex
	declared map[domain.ExtensionID]declaration
}

func New(
	records Store,
	grants GrantStore,
	emitter port.Emitter,
) *Registry {
	return &Registry{
		records:  record.NewRepository(records, records, emitter, uuid.NewString),
		grants:   grant.New(grants, grants),
		catalog:  contribution.NewCatalog(),
		tools:    tool.NewCatalogue(),
		declared: make(map[domain.ExtensionID]declaration),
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
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.declared[offer.ID].available {
		return fault.Invalid{Reason: fmt.Sprintf(reasonEnabled, offer.ID)}
	}
	r.declared[offer.ID] = declaration{offer: offer}
	return nil
}

func (r *Registry) validate(
	offer Offer,
) error {
	for _, provided := range offer.Provides {
		if _, _, ok := splitRef(provided.Ref); !ok {
			return fault.Invalid{Reason: fmt.Sprintf(reasonRef, provided.Ref)}
		}
	}
	return contribution.Check(offer.Entry.Contributions)
}

func (r *Registry) Enable(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	held, ok := r.lookup(id)
	if !ok {
		return fault.NotFound{What: fmt.Sprintf(whatExtension, id)}
	}
	if err := r.requireFree(held.offer); err != nil {
		return err
	}
	definitions, err := tool.Build(id.String(), held.offer.Tools)
	if err != nil {
		return err
	}
	entry := held.offer.Entry
	entry.ID = id.String()
	if err = r.catalog.Enable(entry); err != nil {
		return err
	}
	if err = r.records.Change(ctx, id, (*Record).Enable); err != nil {
		r.catalog.Disable(id.String())
		return err
	}
	r.tools.Set(id.String(), definitions)
	r.amend(id, func(held declaration) declaration {
		held.available = true
		return held
	})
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
	r.amend(id, func(held declaration) declaration {
		held.available = false
		return held
	})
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
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.declared, id)
	return nil
}

func (r *Registry) Find(
	ctx context.Context,
	id domain.ExtensionID,
) (
	*Record,
	error,
) {
	return r.records.Find(ctx, id)
}

func (r *Registry) Contributions() Snapshot {
	return r.catalog.Snapshot()
}

func (r *Registry) Settings(
	id domain.ExtensionID,
) []Setting {
	held, _ := r.lookup(id)
	return slices.Clone(held.offer.Entry.Contributions.Settings)
}

func (r *Registry) Uses(
	id domain.ExtensionID,
) []string {
	held, _ := r.lookup(id)
	return slices.Clone(held.offer.Uses)
}

func (r *Registry) Catalogue() Catalogue {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return Catalogue{Revision: r.catalog.Snapshot().Revision, Interfaces: r.provisions()}
}

func (r *Registry) Route(
	requested string,
) (
	Provision,
	error,
) {
	name, version, ok := splitRef(requested)
	if !ok {
		return Provision{}, fault.Invalid{Reason: fmt.Sprintf(reasonRef, requested)}
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	matches := slices.DeleteFunc(r.provisions(), func(held Provision) bool {
		return !compatible(held, name, version)
	})
	if index := slices.IndexFunc(matches, func(held Provision) bool { return held.Available }); index >= 0 {
		return matches[index], nil
	}
	if len(matches) > 0 {
		return Provision{}, fault.Unavailable{Reason: fmt.Sprintf(reasonOff, matches[0].Provider)}
	}
	return Provision{}, fault.NotFound{What: fmt.Sprintf(whatInterface, requested)}
}

func (r *Registry) lookup(
	id domain.ExtensionID,
) (
	held declaration,
	ok bool,
) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	held, ok = r.declared[id]
	return held, ok
}

func (r *Registry) amend(
	id domain.ExtensionID,
	change func(declaration) declaration,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	held, ok := r.declared[id]
	if !ok {
		return
	}
	r.declared[id] = change(held)
}

func (r *Registry) requireFree(
	offer Offer,
) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	taken := r.provisions()
	for _, provided := range offer.Provides {
		name, version, _ := splitRef(provided.Ref)
		index := slices.IndexFunc(taken, func(held Provision) bool {
			return held.Available && held.Provider != offer.ID && sameMajor(held, name, version)
		})
		if index >= 0 {
			return verdict.Refused{Reason: fmt.Sprintf(reasonTaken, name, versionSeparator, major(version), taken[index].Provider)}
		}
	}
	return nil
}

func (r *Registry) provisions() (
	all []Provision,
) {
	for id, held := range r.declared {
		for _, provided := range held.offer.Provides {
			name, version, _ := splitRef(provided.Ref)
			all = append(all, Provision{
				Interface: name,
				Version:   version,
				Provider:  id,
				Available: held.available,
				Functions: slices.Clone(provided.Functions),
				Events:    slices.Clone(provided.Events),
			})
		}
	}
	slices.SortFunc(all, byInterface)
	return all
}

func byInterface(
	a Provision,
	b Provision,
) int {
	return cmp.Or(cmp.Compare(a.Interface, b.Interface), cmp.Compare(a.Provider, b.Provider))
}

func compatible(
	provision Provision,
	name string,
	version string,
) bool {
	return sameMajor(provision, name, version) &&
		record.Version(provision.Version).Compare(record.Version(version)) >= 0
}

func sameMajor(
	provision Provision,
	name string,
	version string,
) bool {
	return provision.Interface == name && major(provision.Version) == major(version)
}

func major(
	version string,
) string {
	head, _, _ := strings.Cut(version, majorSeparator)
	return head
}

func splitRef(
	ref string,
) (
	name string,
	version string,
	ok bool,
) {
	name, version, ok = strings.Cut(ref, versionSeparator)
	return name, version, ok && name != "" && major(version) != ""
}
