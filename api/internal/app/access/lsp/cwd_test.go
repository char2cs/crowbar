package lsp_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	accesslsp "github.com/char2cs/crowbar/api/internal/app/access/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

func TestAccessor_ThreadsInOneDirectoryShareSession(t *testing.T) {
	engine := &fakeEngine{}
	observer := accesslsp.New(engine, engine, engine, engine, fakeThreads{threadA: repoCwd, threadB: repoCwd}).Observer

	_, errA := observer.Status(context.Background(), threadA, file)
	_, errB := observer.Status(context.Background(), threadB, file)

	require.NoError(t, errA)
	require.NoError(t, errB)
	require.Len(t, engine.seen, 2)
	require.Equal(t, engine.seen[0], engine.seen[1])
}

func TestAccessor_UnknownThreadRefusesWithoutEngineCall(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name string
		call func(
			engine *fakeEngine,
			threads accesslsp.Threads,
		) error
	}{
		{
			name: "assistant",
			call: func(
				engine *fakeEngine,
				threads accesslsp.Threads,
			) error {
				_, err := accesslsp.New(engine, engine, engine, engine, threads).Assistant.Completion(ctx, "missing", file, span.Position{})
				return err
			},
		},
		{
			name: "opener",
			call: func(
				engine *fakeEngine,
				threads accesslsp.Threads,
			) error {
				return accesslsp.New(engine, engine, engine, engine, threads).Opener.DidOpen(ctx, "missing", file, "go", "")
			},
		},
		{
			name: "observer",
			call: func(
				engine *fakeEngine,
				threads accesslsp.Threads,
			) error {
				_, err := accesslsp.New(engine, engine, engine, engine, threads).Observer.Diagnostics(ctx, "missing")
				return err
			},
		},
		{
			name: "lifecycle",
			call: func(
				engine *fakeEngine,
				threads accesslsp.Threads,
			) error {
				_, err := accesslsp.New(engine, engine, engine, engine, threads).Lifecycle.Restart(ctx, "missing", file)
				return err
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			engine := &fakeEngine{}

			require.ErrorIs(t, tc.call(engine, fakeThreads{threadA: repoCwd}), errUnknownThread)

			require.Empty(t, engine.seen)
		})
	}
}
