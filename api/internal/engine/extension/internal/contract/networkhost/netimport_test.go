package networkhost_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/networkhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processgate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/keychain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witnet "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/net"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func (h *harness) network(
	grants grantBook,
	hosts ...string,
) (
	network *networkhost.Netimport,
) {
	return networkhost.NewNetimport(importOwner, h.gate(grants), hostList(hosts), h.broker)
}

func echo(
	w http.ResponseWriter,
	r *http.Request,
) {
	body, _ := io.ReadAll(r.Body)
	w.Header().Set("X-Seen", r.Header.Get("X-Send"))
	w.WriteHeader(http.StatusTeapot)
	_, _ = w.Write(append([]byte(r.Method+":"), body...))
}

func echoServer(
	t *testing.T,
) (
	server *httptest.Server,
	host string,
) {
	t.Helper()
	server = httptest.NewTLSServer(http.HandlerFunc(echo))
	t.Cleanup(server.Close)
	parsed, err := url.Parse(server.URL)
	require.NoError(t, err)
	return server, parsed.Hostname()
}

func TestNetImportFetchesGrantedHosts(t *testing.T) {
	server, host := echoServer(t)
	h := newHarness(t, server.Client(), memoryVault{})
	body := []byte("payload")
	req := witnet.Request{
		Method:  http.MethodPost,
		Url:     server.URL + "/path",
		Headers: []witabi.Tuple2[string, string]{{F0: "X-Send", F1: "yes"}},
		Body:    &body,
	}

	result, err := h.network(grantBook{"net:" + host: nil}, host).Fetch(h.ctx(), req)

	require.NoError(t, err)
	require.False(t, result.Failed)
	require.EqualValues(t, http.StatusTeapot, result.Ok.Status)
	require.Equal(t, "POST:payload", string(result.Ok.Body))
	require.Contains(t, result.Ok.Headers, witabi.Tuple2[string, string]{F0: "X-Seen", F1: "yes"})
}

func TestNetImportChecksTheHostGrantBeforeTheBroker(t *testing.T) {
	server, host := echoServer(t)
	tests := []struct {
		name       string
		url        string
		grants     grantBook
		want       wittypes.Error
		wantLeases int
	}{
		{name: "host not listed", url: server.URL, grants: grantBook{}, want: refused(notListed)},
		{name: "host waits for approval", url: server.URL, grants: grantBook{"net:" + host: needsApproval("net:" + host)}, want: needsApprovalWire("net:" + host), wantLeases: 1},
		{name: "malformed url", url: "http://[::1", grants: grantBook{}, want: wittypes.ErrorInvalid{Value: "malformed url"}},
		{name: "no host", url: "https:///path", grants: grantBook{}, want: wittypes.ErrorInvalid{Value: "url has no host"}},
		{name: "plain http is invalid", url: "http://" + host, grants: grantBook{"net:" + host: nil}, want: wittypes.ErrorInvalid{Value: "only https is allowed"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t, server.Client(), memoryVault{})

			result, err := h.network(tt.grants, host).Fetch(h.ctx(), witnet.Request{Method: http.MethodGet, Url: tt.url})

			require.NoError(t, err)
			require.True(t, result.Failed)
			require.Equal(t, tt.want, result.Err)
			require.Len(t, h.leases.traces, tt.wantLeases)
		})
	}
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
	grants processgate.ProcessGrants,
) (
	gate *processgate.ProcessGate,
) {
	return processgate.NewProcessGate(importOwner, grants, h.leases)
}

func (h *harness) roots(
	allocated ...string,
) (
	roots *processgate.ProcessRoots,
) {
	return processgate.NewProcessRoots(importOwner, allocatedDirs{dirs: allocated})
}

type failedCalls struct {
	traces  []trace.ID
	reasons []string
	err     error
}

func (f *failedCalls) FailCall(
	_ context.Context,
	trace trace.ID,
	reason string,
) error {
	f.traces = append(f.traces, trace)
	f.reasons = append(f.reasons, reason)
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
		return verdict.Denied{Denial: verdict.Refused{Reason: notListed}}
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

type hostList []string

func (h hostList) Hosts(
	_ context.Context,
	_ extension.ID,
) (
	[]string,
	error,
) {
	return h, nil
}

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
		broker.SystemClock(),
		t.TempDir(),
		home,
		client,
		vault,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	require.NoError(t, err)
	built := contextFor(origin.User())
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
	return verdict.Denied{Denial: verdict.NeedsApproval{Grant: capability}}
}

func needsApprovalWire(
	grant string,
) (
	wired wittypes.Error,
) {
	return wittypes.ErrorDenied{Value: wittypes.DenialNeedsApproval{Value: grant}}
}

type allocatedDirs struct {
	dirs []string
	err  error
}

func (a allocatedDirs) Allocated(
	_ context.Context,
	_ extension.ID,
	_ string,
) (
	[]string,
	error,
) {
	return a.dirs, a.err
}

func contextFor(
	source origin.Origin,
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
