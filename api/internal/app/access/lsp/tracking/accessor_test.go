package tracking_test

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/app/access/lsp/tracking"
	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

var errUnknownThread = errors.New("unknown thread")

const (
	threadA = "thread-a"
	repoCwd = "/work/feat"
	file    = "main.go"
)

type session struct {
	cwd          string
	worktreePath string
}

type fakeEngine struct {
	tracking.Engine
	seen []session
}

func (f *fakeEngine) record(
	cwd string,
	worktreePath string,
) {
	f.seen = append(f.seen, session{cwd: cwd, worktreePath: worktreePath})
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
