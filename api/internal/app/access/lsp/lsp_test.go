package lsp_test

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/char2cs/crowbar/api/internal/app/access/lsp/assistance"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/navigation"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/server"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/tracking"
	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

var errUnknownThread = errors.New("unknown thread")

const (
	threadA = "thread-a"
	threadB = "thread-b"
	repoCwd = "/work/feat"
	file    = "main.go"
)

type session struct {
	cwd          string
	worktreePath string
}

type (
	assistanceEngine = assistance.Engine
	navigationEngine = navigation.Engine
	serverEngine     = server.Engine
	trackingEngine   = tracking.Engine
)

type fakeEngine struct {
	assistanceEngine
	navigationEngine
	serverEngine
	trackingEngine
	seen []session
}

func (f *fakeEngine) record(
	cwd string,
	worktreePath string,
) {
	f.seen = append(f.seen, session{cwd: cwd, worktreePath: worktreePath})
}

func (f *fakeEngine) Completion(
	_ context.Context,
	cwd string,
	worktreePath string,
	_ string,
	_ span.Position,
) (
	raw json.RawMessage,
	err error,
) {
	f.record(cwd, worktreePath)
	return json.RawMessage(`[]`), nil
}

func (f *fakeEngine) DidOpen(
	_ context.Context,
	cwd string,
	worktreePath string,
	_ string,
	_ string,
	_ string,
) error {
	f.record(cwd, worktreePath)
	return nil
}

func (f *fakeEngine) DiagnosticsSnapshot(
	cwd string,
) []domlsp.Diagnostic {
	f.record(cwd, cwd)
	return []domlsp.Diagnostic{}
}

func (f *fakeEngine) Status(
	cwd string,
	_ string,
) domlsp.ServerStatus {
	f.record(cwd, cwd)
	return domlsp.ServerStatus{}
}

func (f *fakeEngine) Restart(
	_ context.Context,
	cwd string,
	_ string,
) (
	status domlsp.ServerStatus,
	err error,
) {
	f.record(cwd, cwd)
	return domlsp.ServerStatus{}, nil
}

type fakeThreads map[string]string

func (t fakeThreads) Cwd(
	_ context.Context,
	threadID string,
) (
	cwd string,
	err error,
) {
	cwd, ok := t[threadID]
	if !ok {
		return "", errUnknownThread
	}
	return cwd, nil
}
