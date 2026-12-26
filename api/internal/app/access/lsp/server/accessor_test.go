package server_test

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/char2cs/crowbar/api/internal/app/access/lsp/server"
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
	server.Engine
	seen []session
}

func (f *fakeEngine) record(
	cwd string,
	worktreePath string,
) {
	f.seen = append(f.seen, session{cwd: cwd, worktreePath: worktreePath})
}

func (f *fakeEngine) ExecuteCommand(
	_ context.Context,
	cwd string,
	worktreePath string,
	_ string,
	_ string,
	_ json.RawMessage,
) (
	result domlsp.CommandResult,
	err error,
) {
	f.record(cwd, worktreePath)
	return domlsp.CommandResult{}, nil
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
