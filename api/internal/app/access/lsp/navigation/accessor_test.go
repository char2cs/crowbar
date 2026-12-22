package navigation_test

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/char2cs/crowbar/api/internal/app/access/lsp/navigation"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/edit"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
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
	navigation.Engine
	seen []session
}

func (f *fakeEngine) record(
	cwd string,
	worktreePath string,
) {
	f.seen = append(f.seen, session{cwd: cwd, worktreePath: worktreePath})
}

func (f *fakeEngine) Rename(
	_ context.Context,
	cwd string,
	worktreePath string,
	_ string,
	_ span.Position,
	_ string,
) (
	applied edit.WorkspaceEdit,
	err error,
) {
	f.record(cwd, worktreePath)
	return edit.WorkspaceEdit{}, nil
}

func (f *fakeEngine) DocumentSymbol(
	_ context.Context,
	cwd string,
	worktreePath string,
	_ string,
) (
	raw json.RawMessage,
	err error,
) {
	f.record(cwd, worktreePath)
	return json.RawMessage(`[]`), nil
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
