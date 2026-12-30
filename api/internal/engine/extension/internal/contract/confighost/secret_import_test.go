package confighost_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	witsecret "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/secret"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/confighost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processgate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/keychain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	"github.com/char2cs/crowbar/api/internal/internal/system"
)

const secretName = "token"

func (h *harness) secrets(
	grants grantBook,
) (
	secrets witsecret.Host,
) {
	return confighost.NewSecret(importOwner, h.gate(grants), h.broker)
}

func TestSecretImportStoresOnlyItsOwnNames(t *testing.T) {
	items := map[string]string{}
	h := newHarness(t, http.DefaultClient, memoryVault{items: items})
	secrets := h.secrets(grantBook{"secret": nil})

	missing, err := secrets.Get(h.ctx(), secretName)
	require.NoError(t, err)
	require.Equal(t, witabi.Result[*string, wittypes.Error]{}, missing)
	set, err := secrets.Set(h.ctx(), secretName, "s3cret")
	require.NoError(t, err)
	require.False(t, set.Failed)
	require.Equal(t, map[string]string{"crowbar.ext.ext-a.token": "s3cret", "crowbar.ext.ext-a": "token"}, items)
	got, err := secrets.Get(h.ctx(), secretName)
	require.NoError(t, err)
	require.Equal(t, "s3cret", *got.Ok)
	deleted, err := secrets.Delete(h.ctx(), secretName)
	require.NoError(t, err)
	require.False(t, deleted.Failed)
	require.Empty(t, items)
}

func TestSecretImportChecksTheGrantFirst(t *testing.T) {
	tests := []struct {
		name       string
		grants     grantBook
		want       wittypes.Error
		wantLeases int
	}{
		{name: "not listed", grants: grantBook{}, want: refused(notListed)},
		{name: "needs approval", grants: grantBook{"secret": needsApproval("secret")}, want: needsApprovalWire("secret"), wantLeases: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items := map[string]string{}
			h := newHarness(t, http.DefaultClient, memoryVault{items: items})
			secrets := h.secrets(tt.grants)

			got, err := secrets.Get(h.ctx(), secretName)
			require.NoError(t, err)
			set, err := secrets.Set(h.ctx(), secretName, "x")
			require.NoError(t, err)
			deleted, err := secrets.Delete(h.ctx(), secretName)
			require.NoError(t, err)

			require.Equal(t, tt.want, got.Err)
			require.Equal(t, tt.want, set.Err)
			require.Equal(t, tt.want, deleted.Err)
			require.Empty(t, items)
			require.Len(t, h.leases.traces, tt.wantLeases*3)
		})
	}
}

func TestSecretImportAnswersUnavailableWithoutAKeychain(t *testing.T) {
	h := newHarness(t, http.DefaultClient, memoryVault{err: keychain.ErrNoKeychain})
	secrets := h.secrets(grantBook{"secret": nil})

	got, err := secrets.Get(h.ctx(), secretName)

	require.NoError(t, err)
	require.Equal(t, wittypes.ErrorUnavailable{Value: "no keychain on this host"}, got.Err)
}

type harness struct {
	space  string
	home   string
	broker broker.Broker
	leases *failedCalls
	built  model.Context
}

func (h *harness) ctx() context.Context {
	return bound.Bind(context.Background(), h.built)
}

func (h *harness) gate(
	grants processport.ProcessGrants,
) (
	gate processgate.Requirer,
) {
	return processgate.NewGate(importOwner, grants, h.leases, func(extension.ID) {})
}

type failedCalls struct {
	traces  []trace.ID
	reasons []string
	err     error
}

func (f *failedCalls) FailCall(
	_ context.Context,
	traceID trace.ID,
	cause error,
) error {
	f.traces = append(f.traces, traceID)
	f.reasons = append(f.reasons, cause.Error())
	return f.err
}

type grantBook map[string]error

func (b grantBook) Check(
	_ context.Context,
	_ extension.ID,
	capability registry.Capability,
) error {
	result, listed := b[string(capability)]
	if !listed {
		return verdict.Denied{Denial: verdict.Refuse(notListed)}
	}
	return result
}

const (
	importOwner  extension.ID = "ext-a"
	importTrace  trace.ID     = "trace-1"
	shortWait                 = 50 * time.Millisecond
	notListed                 = "not in manifest"
	shellProgram              = "sh"
)

func newHarness(
	t *testing.T,
	client *http.Client,
	vault memoryVault,
) (
	h *harness,
) {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	space := filepath.Join(home, "space")
	require.NoError(t, os.Mkdir(space, 0o755))
	limits := broker.DefaultLimits()
	limits.DrainWait = shortWait
	limits.Grace = shortWait
	host, err := broker.New(
		[]string{"PATH=" + os.Getenv("PATH")},
		limits,
		system.NewClock(),
		t.TempDir(),
		home,
		client,
		vault,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	require.NoError(t, err)
	built := contextFor(event.UserOrigin())
	built.SpaceRoot = space
	built.TraceID = importTrace
	return &harness{
		space:  space,
		home:   home,
		broker: host,
		leases: &failedCalls{},
		built:  built,
	}
}

type memoryVault struct {
	items map[string]string
	err   error
}

func (m memoryVault) Get(
	key string,
) (
	value string,
	err error,
) {
	if m.err != nil {
		return "", m.err
	}
	value, ok := m.items[key]
	if !ok {
		return "", keychain.ErrSecretMissing
	}
	return value, nil
}

func (m memoryVault) Set(
	key string,
	value string,
) error {
	if m.err != nil {
		return m.err
	}
	m.items[key] = value
	return nil
}

func (m memoryVault) Delete(
	key string,
) error {
	delete(m.items, key)
	return nil
}

func refused(
	reason string,
) wittypes.Error {
	return wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: reason}}
}

func needsApproval(
	capability string,
) error {
	return verdict.Denied{Denial: verdict.RequireApproval("git", capability)}
}

func needsApprovalWire(
	grant string,
) (
	wired wittypes.Error,
) {
	return wittypes.ErrorDenied{Value: wittypes.DenialNeedsApproval{Value: grant}}
}

func contextFor(
	source event.Origin,
) model.Context {
	return model.Context{
		HostID:         "host",
		SpaceID:        "space-1",
		SpaceRoot:      "/work",
		FolderID:       "folder-1",
		FolderKey:      "repo:/a",
		ThreadID:       "thread-1",
		OwnedFolder:    "repo:/",
		Cwd:            "/work/a",
		TraceID:        "trace-1",
		IdempotencyKey: "key-1",
		Origin:         source,
		Deadline:       time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC).Add(ceiling.CallWallClock),
	}
}
