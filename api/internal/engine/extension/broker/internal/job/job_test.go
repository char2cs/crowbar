package job_test

import (
	"bufio"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/binpath"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/job"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/job/internal/keep"
	brokernet "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/net"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/orphan"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/work"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
)

const (
	owner = extension.ID("ext-a")
	all   = 1 << 26
	limit = 64
)

type wallClock struct{}

func (wallClock) Now() time.Time {
	return time.Now()
}

func (wallClock) After(
	delay time.Duration,
) <-chan time.Time {
	return time.After(delay)
}

func (wallClock) AfterFunc(
	delay time.Duration,
	fire func(),
) budget.Timer {
	return time.AfterFunc(delay, fire)
}

type limitClock struct {
	wallClock
	armed chan expiry
}

type expiry struct {
	delay time.Duration
	fire  func()
}

func (c limitClock) AfterFunc(
	delay time.Duration,
	fire func(),
) budget.Timer {
	c.armed <- expiry{delay: delay, fire: fire}
	return time.NewTimer(time.Hour)
}

type keychain map[string]string

func (keychain) Available() (
	bool,
	error,
) {
	return true, nil
}

func (k keychain) Get(
	extensionName string,
	name string,
) (
	string,
	bool,
	error,
) {
	value, found := k[extensionName+"/"+name]
	return value, found, nil
}

func (keychain) Set(
	_ string,
	_ string,
	_ string,
) error {
	return nil
}

func (keychain) Delete(
	_ string,
	_ string,
) error {
	return nil
}

type fixture struct {
	worker  job.Worker
	shelf   job.Shelf
	clock   limitClock
	records string
	dir     string
}

type listening []netip.AddrPort

func (l listening) Listening() (
	[]netip.AddrPort,
	error,
) {
	return l, nil
}

func ready(t *testing.T) fixture {
	t.Helper()
	srv := httptest.NewUnstartedServer(nil)
	t.Cleanup(srv.Close)
	return readyFor(t, srv)
}

func readyFor(
	t *testing.T,
	srv *httptest.Server,
) (
	built fixture,
) {
	t.Helper()
	transport := &http.Transport{}
	if srv.TLS != nil {
		transport, _ = srv.Client().Transport.(*http.Transport)
	}
	streamer := brokernet.NewStreamer(transport, listening{}, slog.New(slog.DiscardHandler))
	shelf, err := keep.New(t.TempDir(), limit)
	require.NoError(t, err)
	records := t.TempDir()
	store, err := orphan.NewStore(records)
	require.NoError(t, err)
	clock := limitClock{armed: make(chan expiry, 16)}
	secrets := keychain{string(owner) + "/token": "hunter2-very-secret"}
	worker := job.New([]string{"PATH=/usr/bin:/bin"}, binpath.NewResolver(), store, secrets, shelf, streamer, clock)
	return fixture{worker: worker, shelf: shelf, clock: clock, records: records, dir: t.TempDir()}
}

func (f fixture) script(
	key string,
	text string,
	args ...string,
) work.Order {
	return work.Order{Owner: owner, Key: key, Program: &work.Program{
		Name:  "bash",
		Args:  append([]string{"-c", text, "bash"}, args...),
		Dir:   f.dir,
		Roots: []string{f.dir},
	}}
}

func (f fixture) start(
	ctx context.Context,
	order work.Order,
	started chan<- string,
) (
	result <-chan work.Result,
) {
	finished := make(chan work.Result, 1)
	go func() {
		finished <- f.worker.Run(ctx, order, func() { started <- order.Key })
	}()
	result = finished
	return result
}

func (f fixture) run(
	t *testing.T,
	order work.Order,
) work.Result {
	t.Helper()
	return <-f.start(t.Context(), order, make(chan string, 1))
}

func (f fixture) kept(
	t *testing.T,
	which work.Which,
) (
	text string,
) {
	t.Helper()
	data, _, err := f.shelf.Read(owner, "k", which, 0, all)
	require.NoError(t, err)
	return string(data)
}

func fifo(
	t *testing.T,
	name string,
) (
	path string,
) {
	t.Helper()
	path = filepath.Join(t.TempDir(), name)
	require.NoError(t, syscall.Mkfifo(path, 0o600))
	return path
}

func holding(
	t *testing.T,
	path string,
) *bufio.Reader {
	t.Helper()
	file, err := os.Open(path)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, file.Close()) })
	reader := bufio.NewReader(file)
	_, err = reader.ReadString('\n')
	require.NoError(t, err)
	return reader
}

func gone(
	t *testing.T,
	reader *bufio.Reader,
) {
	t.Helper()
	_, err := io.Copy(io.Discard, reader)
	require.NoError(t, err)
}

func code(
	value int,
) (
	pointer *int,
) {
	return &value
}

func TestNew_RunsAProgramAndKeepsWhatItPrints(t *testing.T) {
	f := ready(t)
	started := make(chan string, 1)

	got := <-f.start(t.Context(), f.script("k", `echo out; echo err >&2`), started)

	assert.Equal(t, work.Result{Outcome: work.Done, Code: code(0), OutputBytes: 4, LogBytes: 4}, got)
	assert.Equal(t, "out\n", f.kept(t, work.Output))
	assert.Equal(t, "err\n", f.kept(t, work.Log))
	assert.Equal(t, "k", <-started)
}

func TestNew_RefusesAnOrderThatIsNotOnePieceOfWork(t *testing.T) {
	tests := []struct {
		name  string
		order work.Order
	}{
		{"nothing to do", work.Order{Owner: owner, Key: "k"}},
		{"two things to do", work.Order{Owner: owner, Key: "k", Program: &work.Program{}, Web: &work.Web{}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ready(t).run(t, tt.order)

			assert.Equal(t, work.Failed, got.Outcome)
			assert.NotEmpty(t, got.Reason)
		})
	}
}
