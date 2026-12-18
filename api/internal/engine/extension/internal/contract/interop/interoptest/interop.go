package interoptest

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func Approved() interopport.Grants {
	return NewGrants(map[string]error{})
}

func NewDirectory(
	provisions []registry.Provision,
	listed map[domain.ExtensionID][]string,
) interopport.Directory {
	return fakeDirectory{Provisions: provisions, Listed: listed}
}

type fakeDirectory struct {
	Provisions []registry.Provision
	Listed     map[domain.ExtensionID][]string
}

func (d fakeDirectory) Route(
	requested string,
) (
	registry.Provision,
	error,
) {
	for _, provision := range d.Provisions {
		if provision.Interface+"@"+provision.Version != requested {
			continue
		}
		if !provision.Available {
			return registry.Provision{}, fault.Unavailable{Reason: string(provision.Provider) + " is off"}
		}
		return provision, nil
	}
	return registry.Provision{}, fault.NotFound{What: requested}
}

func (d fakeDirectory) Uses(
	id domain.ExtensionID,
) []string {
	return d.Listed[id]
}

func (d fakeDirectory) Catalogue() registry.Catalogue {
	return registry.Catalogue{Interfaces: d.Provisions}
}

func NewGrants(
	verdicts map[string]error,
) interopport.Grants {
	return fakeGrants{Verdicts: verdicts}
}

type fakeGrants struct {
	Verdicts map[string]error
}

func (g fakeGrants) Check(
	_ context.Context,
	_ domain.ExtensionID,
	capability registry.Capability,
) error {
	return g.Verdicts[string(capability)]
}

type Providers interface {
	interopport.Providers
	Served() []ServedCall
}

func NewProviders(
	result string,
	err error,
) Providers {
	return &fakeProviders{result: result, err: err}
}

type fakeProviders struct {
	result string
	err    error
	served []ServedCall
}

func (p *fakeProviders) Served() []ServedCall {
	return p.served
}

func (p *fakeProviders) Serve(
	_ context.Context,
	provider domain.ExtensionID,
	lane interopport.Lane,
	iface string,
	function string,
	args string,
	built model.Context,
	chain scope.Chain,
) (
	result string,
	err error,
) {
	p.served = append(p.served, ServedCall{provider, lane, iface, function, args, built, chain})
	return p.result, p.err
}

const Forge = "crowbar:forge/hosting"

func ForgeDirectory() interopport.Directory {
	return NewDirectory(
		[]registry.Provision{ForgeProvision()},
		map[domain.ExtensionID][]string{"deploy": {Forge + "@1.2.0"}},
	)
}

func ForgeDirectoryWith(
	functions []registry.Function,
) interopport.Directory {
	provision := ForgeProvision()
	provision.Functions = functions
	return NewDirectory(
		[]registry.Provision{provision},
		map[domain.ExtensionID][]string{"deploy": {Forge + "@1.2.0"}},
	)
}

func ForgeProvision() registry.Provision {
	return registry.Provision{
		Interface: Forge,
		Version:   "1.2.0",
		Provider:  "git",
		Available: true,
		Functions: []registry.Function{{Name: "pull-request-for"}},
		Events:    []registry.Event{{Name: "forge.pr-changed"}},
	}
}

func OffDirectory() interopport.Directory {
	provision := ForgeProvision()
	provision.Available = false
	return NewDirectory(
		[]registry.Provision{provision},
		map[domain.ExtensionID][]string{"deploy": {Forge + "@1.2.0"}},
	)
}

type ServedCall struct {
	Provider domain.ExtensionID
	Lane     interopport.Lane
	Iface    string
	Function string
	Args     string
	Built    model.Context
	Chain    scope.Chain
}
