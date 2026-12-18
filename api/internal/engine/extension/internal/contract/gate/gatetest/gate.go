package gatetest

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/boundary"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/rejection"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func NewAllocatedDirs(
	dirs []string,
	err error,
) allocatedDirs {
	return allocatedDirs{Dirs: dirs, Err: err}
}

type allocatedDirs struct {
	Dirs []string
	Err  error
}

func (a allocatedDirs) Allocated(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
) (
	[]string,
	error,
) {
	return a.Dirs, a.Err
}

func NewFailedCalls() *failedCalls {
	return &failedCalls{}
}

type failedCalls struct {
	Traces  []domain.TraceID
	Reasons []string
	Err     error
}

func (f *failedCalls) FailCall(
	_ context.Context,
	trace domain.TraceID,
	reason string,
) error {
	f.Traces = append(f.Traces, trace)
	f.Reasons = append(f.Reasons, reason)
	return f.Err
}

func NewFailingGrants(
	err error,
) failingGrants {
	return failingGrants{Err: err}
}

type failingGrants struct {
	Err error
}

func (f failingGrants) Check(
	_ context.Context,
	_ domain.ExtensionID,
	_ registry.Capability,
) error {
	return f.Err
}

type GrantBook map[string]error

func (b GrantBook) Check(
	_ context.Context,
	_ domain.ExtensionID,
	capability registry.Capability,
) error {
	result, listed := b[string(capability)]
	if !listed {
		return verdict.Denied{Denial: verdict.Refused{Reason: NotListed}}
	}
	return result
}

type Harness struct {
	Space  string
	Home   string
	Broker *broker.Broker
	Leases *failedCalls
	Built  model.Context
}

func (h *Harness) Ctx() (bounded context.Context) {
	return bound.Bind(context.Background(), h.Built)
}

func (h *Harness) Gate(
	grants gate.Grants,
) (
	built gate.Gate,
) {
	return gate.New(ImportOwner, grants, h.Leases)
}

func (h *Harness) Roots(
	allocated ...string,
) (
	roots boundary.Roots,
) {
	return boundary.New(ImportOwner, NewAllocatedDirs(allocated, nil))
}

type HostList []string

func (h HostList) Hosts(
	_ context.Context,
	_ domain.ExtensionID,
) (
	[]string,
	error,
) {
	return h, nil
}

const ImportOwner domain.ExtensionID = "ext-a"

const ImportTrace domain.TraceID = "trace-1"

type MemoryVault struct {
	Items map[string]string
	Err   error
}

func (m MemoryVault) Get(
	key string,
) (
	value string,
	err error,
) {
	if m.Err != nil {
		return "", m.Err
	}
	value, ok := m.Items[key]
	if !ok {
		return "", rejection.ErrSecretMissing
	}
	return value, nil
}

func (m MemoryVault) Set(
	key string,
	value string,
) error {
	if m.Err != nil {
		return m.Err
	}
	m.Items[key] = value
	return nil
}

func (m MemoryVault) Delete(
	key string,
) error {
	delete(m.Items, key)
	return nil
}

func NeedsApproval(
	capability string,
) error {
	return verdict.Denied{Denial: verdict.NeedsApproval{Grant: capability}}
}

func NewHarness(
	t *testing.T,
	client *http.Client,
	vault MemoryVault,
) (
	h *Harness,
) {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	space := filepath.Join(home, "space")
	require.NoError(t, os.Mkdir(space, 0o755))
	limits := broker.DefaultLimits()
	limits.DrainWait = ShortWait
	limits.Grace = ShortWait
	host, err := broker.New(
		[]string{"PATH=" + os.Getenv("PATH")},
		limits,
		broker.SystemClock(),
		t.TempDir(),
		home,
		client,
		vault,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	require.NoError(t, err)
	call := scopetest.SampleCall()
	call.SpaceRoot = space
	call.TraceID = ImportTrace
	built := scopetest.NewContract().Action(call, domain.UserOrigin())
	return &Harness{
		Space:  space,
		Home:   home,
		Broker: host,
		Leases: NewFailedCalls(),
		Built:  built,
	}
}

const NotListed = "not in manifest"

const ShellProgram = "sh"

const ShortWait = 50 * time.Millisecond

type TemplateBook map[string]broker.Command

func (b TemplateBook) Template(
	_ domain.ExtensionID,
	name string,
) (
	command broker.Command,
	declared bool,
) {
	command, declared = b[name]
	return command, declared
}
