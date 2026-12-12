package lsp_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	accesslsp "github.com/char2cs/crowbar/api/internal/app/access/lsp"
	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/lsp"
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

type fakeEngine struct {
	workbench.Engine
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
	_ domlsp.Position,
) (
	raw json.RawMessage,
	err error,
) {
	f.record(cwd, worktreePath)
	return json.RawMessage(`[]`), nil
}

func (f *fakeEngine) Rename(
	_ context.Context,
	cwd string,
	worktreePath string,
	_ string,
	_ domlsp.Position,
	_ string,
) (
	edit domlsp.WorkspaceEdit,
	err error,
) {
	f.record(cwd, worktreePath)
	return domlsp.WorkspaceEdit{}, nil
}

func (f *fakeEngine) CodeLens(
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

func TestNew_EachGroupKeysEngineSessionByThreadCwd(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name string
		call func(
			engine workbench.Engine,
			threads accesslsp.Threads,
		) error
	}{
		{
			name: "assistant",
			call: func(
				engine workbench.Engine,
				threads accesslsp.Threads,
			) error {
				_, err := accesslsp.NewAssistant(engine, threads).Completion(ctx, threadA, file, domlsp.Position{})
				return err
			},
		},
		{
			name: "navigator",
			call: func(
				engine workbench.Engine,
				threads accesslsp.Threads,
			) error {
				_, err := accesslsp.NewNavigator(engine, threads).Rename(ctx, threadA, file, domlsp.Position{}, "x")
				return err
			},
		},
		{
			name: "actions",
			call: func(
				engine workbench.Engine,
				threads accesslsp.Threads,
			) error {
				_, err := accesslsp.NewActions(engine, threads).CodeLens(ctx, threadA, file)
				return err
			},
		},
		{
			name: "outline",
			call: func(
				engine workbench.Engine,
				threads accesslsp.Threads,
			) error {
				_, err := accesslsp.NewOutline(engine, threads).DocumentSymbol(ctx, threadA, file)
				return err
			},
		},
		{
			name: "commander",
			call: func(
				engine workbench.Engine,
				threads accesslsp.Threads,
			) error {
				_, err := accesslsp.NewCommander(engine, threads).ExecuteCommand(ctx, threadA, file, "cmd", nil)
				return err
			},
		},
		{
			name: "opener",
			call: func(
				engine workbench.Engine,
				threads accesslsp.Threads,
			) error {
				return accesslsp.NewOpener(engine, threads).DidOpen(ctx, threadA, file, "go", "package main")
			},
		},
		{
			name: "observer",
			call: func(
				engine workbench.Engine,
				threads accesslsp.Threads,
			) error {
				_, err := accesslsp.NewObserver(engine, threads).Diagnostics(ctx, threadA)
				return err
			},
		},
		{
			name: "lifecycle",
			call: func(
				engine workbench.Engine,
				threads accesslsp.Threads,
			) error {
				_, err := accesslsp.NewLifecycle(engine, threads).Restart(ctx, threadA, file)
				return err
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			engine := &fakeEngine{}

			require.NoError(t, tc.call(engine, fakeThreads{threadA: repoCwd}))

			require.Equal(t, []session{{cwd: repoCwd, worktreePath: repoCwd}}, engine.seen)
		})
	}
}
