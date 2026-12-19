package consumerhost_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/export"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type fakeInstance struct {
	Calls   []recordedCall
	Results []any
	Err     error
	Inspect func(Ctx context.Context)
}

func (f *fakeInstance) Call(
	ctx context.Context,
	export string,
	args ...any,
) (
	results []any,
	err error,
) {
	call := recordedCall{Export: export, Args: args}
	call.Bound, call.WasBound = bound.Bound(ctx)
	call.Deadline, call.HasLimit = ctx.Deadline()
	f.Calls = append(f.Calls, call)
	if f.Inspect != nil {
		f.Inspect(ctx)
	}
	return f.Results, f.Err
}

func (f *fakeInstance) Usage() runtime.Usage { return runtime.Usage{} }

func (f *fakeInstance) Close(context.Context) error { return nil }

func NewExports(
	instance *fakeInstance,
) export.Exports {
	return NewContract().Exports(instance)
}

type recordedCall struct {
	Export   string
	Args     []any
	Bound    model.Context
	WasBound bool
	Deadline time.Time
	HasLimit bool
}

func UserContext(
	t *testing.T,
) model.Context {
	t.Helper()
	return NewContract().Action(SampleCall(), domain.UserOrigin())
}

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

type providersFake interface {
	interopport.Providers
	Served() []servedCall
}

func NewProviders(
	result string,
	err error,
) providersFake {
	return &fakeProviders{result: result, err: err}
}

type fakeProviders struct {
	result string
	err    error
	served []servedCall
}

func (p *fakeProviders) Served() []servedCall {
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
	p.served = append(p.served, servedCall{provider, lane, iface, function, args, built, chain})
	return p.result, p.err
}

const Forge = "crowbar:forge/hosting"

func ForgeDirectory() interopport.Directory {
	return NewDirectory(
		[]registry.Provision{ForgeProvision()},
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

type servedCall struct {
	Provider domain.ExtensionID
	Lane     interopport.Lane
	Iface    string
	Function string
	Args     string
	Built    model.Context
	Chain    scope.Chain
}

func Epoch() time.Time {
	return time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
}

func NewFixedClock(
	at time.Time,
) fixedClock {
	return fixedClock{at: at}
}

type fixedClock struct{ at time.Time }

func (c fixedClock) Now() time.Time { return c.at }

func NewContract() contract.Contract {
	return contract.New(NewFixedClock(Epoch()), NewMemoryLedger())
}

func SampleCall() scope.Call {
	return scope.Call{
		Scope: scope.Scope{
			HostID:      "host",
			SpaceID:     "space-1",
			SpaceRoot:   "/work",
			FolderID:    "folder-1",
			FolderKey:   "repo:/a",
			ThreadID:    "thread-1",
			OwnedFolder: "repo:/",
			Cwd:         "/work/a",
			TraceID:     "trace-1",
		},
		IdempotencyKey: "key-1",
	}
}

func Descend(
	path []domain.ExtensionID,
) (
	chain scope.Chain,
	err error,
) {
	for _, extension := range path {
		chain, err = chain.Descend(extension)
		if err != nil {
			return chain, err
		}
	}
	return chain, nil
}

type memoryLedger struct {
	Entries map[keyed.Key]remembered
}

func (l *memoryLedger) Replay(
	_ context.Context,
	key keyed.Key,
	args []byte,
) (
	result []byte,
	found bool,
	err error,
) {
	entry, ok := l.Entries[key]
	if !ok {
		return nil, false, nil
	}
	if !bytes.Equal(entry.Args, args) {
		return nil, false, fault.Invalid{Reason: "replay diverged"}
	}
	return entry.Result, true, nil
}

func (l *memoryLedger) Remember(
	_ context.Context,
	key keyed.Key,
	args []byte,
	result []byte,
) error {
	l.Entries[key] = remembered{Args: args, Result: result}
	return nil
}

func NewMemoryLedger() *memoryLedger {
	return &memoryLedger{Entries: map[keyed.Key]remembered{}}
}

type remembered struct {
	Args   []byte
	Result []byte
}
