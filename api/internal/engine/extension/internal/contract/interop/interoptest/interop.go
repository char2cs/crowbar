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

func Approved() FakeGrants {
	return FakeGrants{Verdicts: map[string]error{}}
}

type FakeDirectory struct {
	Provisions []registry.Provision
	Listed     map[domain.ExtensionID][]string
}

func (d FakeDirectory) Route(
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

func (d FakeDirectory) Uses(
	id domain.ExtensionID,
) []string {
	return d.Listed[id]
}

func (d FakeDirectory) Catalogue() registry.Catalogue {
	return registry.Catalogue{Interfaces: d.Provisions}
}

type FakeGrants struct {
	Verdicts map[string]error
}

func (g FakeGrants) Check(
	_ context.Context,
	_ domain.ExtensionID,
	capability registry.Capability,
) error {
	return g.Verdicts[string(capability)]
}

type FakeProviders struct {
	Result string
	Err    error
	Served []ServedCall
}

func (p *FakeProviders) Serve(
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
	p.Served = append(p.Served, ServedCall{provider, lane, iface, function, args, built, chain})
	return p.Result, p.Err
}

const Forge = "crowbar:forge/hosting"

func ForgeDirectory() FakeDirectory {
	return FakeDirectory{
		Provisions: []registry.Provision{ForgeProvision()},
		Listed:     map[domain.ExtensionID][]string{"deploy": {Forge + "@1.2.0"}},
	}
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

func OffDirectory() FakeDirectory {
	off := ForgeDirectory()
	off.Provisions[0].Available = false
	return off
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
