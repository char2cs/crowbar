package main

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

const generousTimeout = time.Minute

type rig struct {
	deps ext
	out  *bytes.Buffer
	home string
}

type seen struct {
	method string
	path   string
	body   string
}

type engine struct {
	mu      sync.Mutex
	replies map[string]string
	calls   []seen
}

func (e *engine) serve(
	w http.ResponseWriter,
	req *http.Request,
) {
	raw, _ := io.ReadAll(req.Body)
	e.mu.Lock()
	defer e.mu.Unlock()
	e.calls = append(e.calls, seen{method: req.Method, path: req.URL.Path, body: string(raw)})
	_, _ = io.WriteString(w, e.replies[req.Method])
}

func (e *engine) seen() (
	calls []seen,
) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append(calls, e.calls...)
}

func newRig(
	t *testing.T,
	socket string,
	timeout time.Duration,
) rig {
	t.Helper()
	home := t.TempDir()
	out := &bytes.Buffer{}
	local := extension.NewLocal(home, filepath.Join(home, extensionDatabase), slog.New(slog.NewTextHandler(io.Discard, nil)))
	return rig{
		deps: ext{socket: socket, timeout: timeout, local: local, out: out, emit: textEmitter{local: local}},
		out:  out,
		home: home,
	}
}

func noEngine(
	t *testing.T,
) rig {
	t.Helper()
	return newRig(t, filepath.Join(t.TempDir(), "absent.sock"), generousTimeout)
}

func withEngine(
	t *testing.T,
	replies map[string]string,
) (
	r rig,
	held *engine,
) {
	t.Helper()
	held = &engine{replies: replies}
	return newRig(t, unixTestServer(t, held.serve), generousTimeout), held
}

func reply(
	body string,
) map[string]string {
	return map[string]string{http.MethodGet: body, http.MethodPost: body, http.MethodDelete: body}
}

type exitCase struct {
	name string
	err  error
	want int
}

func TestExitCodeOf(t *testing.T) {
	tests := []exitCase{
		{"a usage error", usage(errors.New("bad flag")), 2},
		{"an unreachable engine", errors.Join(errors.New("ctx"), errUnreachable), 19},
		{"a refusal from the engine", errors.New("downgrade refused: 1.0.0 is below installed 2.0.0"), 12},
		{"anything else", errors.New("boom"), 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c exitCase) check(t *testing.T) {
	assert.Equal(t, c.want, exitCodeOf(c.err))
}

type usageCase struct {
	name string
	args []string
}

func TestExtUsageErrorsExitTwo(t *testing.T) {
	tests := []usageCase{
		{"install without a file", []string{"ext", "install"}},
		{"install with two files", []string{"ext", "install", "a", "b"}},
		{"uninstall without an id", []string{"ext", "uninstall"}},
		{"list with an argument", []string{"ext", "list", "x"}},
		{"an unknown flag", []string{"ext", "list", "--nope"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c usageCase) check(t *testing.T) {
	root := newRootCmd()
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	root.SetArgs(c.args)

	err := root.Execute()

	assert.Equal(t, 2, exitCodeOf(err))
}

func commandNames(
	cmd *cobra.Command,
) (
	names []string,
) {
	for _, sub := range cmd.Commands() {
		names = append(names, sub.Name())
		names = append(names, commandNames(sub)...)
	}
	return names
}

func TestExtOffersNoWayToTurnAnExtensionOn(t *testing.T) {
	ext, _, err := newRootCmd().Find([]string{"ext"})
	require.NoError(t, err)

	names := commandNames(ext)

	assert.ElementsMatch(t, []string{"install", "uninstall", "list"}, names)
	for _, forbidden := range []string{"enable", "approve", "grant", "on", "start"} {
		assert.NotContains(t, names, forbidden)
	}
}

func TestEngineThatAcceptsButNeverAnswersExitsNineteen(t *testing.T) {
	release := make(chan struct{})
	socket := unixTestServer(t, func(
		_ http.ResponseWriter,
		_ *http.Request,
	) {
		<-release
	})
	t.Cleanup(func() { close(release) })
	r := newRig(t, socket, 50*time.Millisecond)

	err := runList(t.Context(), r.deps)

	require.Error(t, err)
	assert.Equal(t, 19, exitCodeOf(err))
	assert.Contains(t, err.Error(), "did not answer")
}

func TestEngineAnswersThatAreNotEnvelopesFail(t *testing.T) {
	r, _ := withEngine(t, reply(`<html>`))

	err := runList(t.Context(), r.deps)

	require.Error(t, err)
	assert.Equal(t, 1, exitCodeOf(err))
}

func TestEmitters(t *testing.T) {
	var asText, asJSON bytes.Buffer

	require.NoError(t, textEmitter{}.record(&asText, summary("quill", "1.0.0", "off")))
	require.NoError(t, jsonEmitter{}.record(&asJSON, summary("quill", "1.0.0", "off")))

	assert.Equal(t, "quill 1.0.0 off\n", asText.String())
	assert.JSONEq(t, `{"id":"quill","version":"1.0.0","state":"off"}`, asJSON.String())
}
