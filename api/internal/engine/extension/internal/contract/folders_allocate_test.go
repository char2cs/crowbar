package contract_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func retrying(
	key model.FolderKey,
) func(*model.Context) {
	return func(built *model.Context) { built.RetryOf = key }
}

func allocateEach(
	t *testing.T,
	w *world,
	edit func(*model.Context),
	hints []string,
) (
	results []witabi.Result[string, wittypes.Error],
) {
	t.Helper()
	ctx := w.ctx(t, origin.User(), edit)
	for _, hint := range hints {
		result, err := w.api().AllocatePath(ctx, spaceID, hint)
		require.NoError(t, err)
		results = append(results, result)
	}
	return results
}

func TestFoldersAllocatePath(t *testing.T) {
	tests := []struct {
		name  string
		hints []string
		retry model.FolderKey
		want  []allocateCall
	}{
		{name: "one fresh path", hints: []string{"feat"}, want: []allocateCall{{hint: "feat"}}},
		{name: "a retry names the folder it repairs", hints: []string{"feat"}, retry: repoKey, want: []allocateCall{{hint: "feat", retryOf: repoKey}}},
		{name: "two writes in one call both run", hints: []string{"a", "b"}, want: []allocateCall{{hint: "a"}, {hint: "b"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld()

			results := allocateEach(t, w, retrying(tt.retry), tt.hints)

			require.Equal(t, tt.want, w.allocations)
			require.Equal(t, witabi.Result[string, wittypes.Error]{Ok: allocated}, results[0])
		})
	}
}

func TestFoldersAllocatePathReRun(t *testing.T) {
	tests := []struct {
		name string
		hint string
		want witabi.Result[string, wittypes.Error]
	}{
		{name: "the same arguments get the first path back", hint: "feat", want: witabi.Result[string, wittypes.Error]{Ok: allocated}},
		{
			name: "different arguments diverge",
			hint: "other",
			want: witabi.Result[string, wittypes.Error]{
				Err:    wittypes.ErrorInvalid{Value: `contract: folders allocate-path "other": invalid: replay diverged`},
				Failed: true,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shared := newContract()
			first := newWorld()
			first.writes = shared.KeyedWrites(callKey)
			allocateEach(t, first, nil, []string{"feat"})
			rerun := newWorld()
			rerun.writes = shared.KeyedWrites(callKey)

			results := allocateEach(t, rerun, nil, []string{tt.hint})

			require.Equal(t, tt.want, results[0])
			require.Len(t, first.allocations, 1)
			require.Empty(t, rerun.allocations)
		})
	}
}

func TestFoldersAllocatePathFailures(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want wittypes.Error
	}{
		{name: "an invalid hint", err: fault.Invalid{Reason: "hint"}, want: wittypes.ErrorInvalid{Value: `contract: folders allocate-path "feat": invalid: hint`}},
		{name: "a store failure", err: fault.Failed{Reason: "disk"}, want: wittypes.ErrorFailed{Value: `contract: folders allocate-path "feat": failed: disk`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld()
			w.allocateErr = tt.err

			results := allocateEach(t, w, nil, []string{"feat"})

			require.Equal(t, tt.want, wiredError(t, results[0].Err))
		})
	}
}
