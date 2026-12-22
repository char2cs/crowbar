package folderhost_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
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
	ctx := w.ctx(t, event.UserOrigin(), edit)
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
			shared := newMemoryLedger()
			first := newWorld()
			first.writes = keyed.New(shared, callKey)
			allocateEach(t, first, nil, []string{"feat"})
			rerun := newWorld()
			rerun.writes = keyed.New(shared, callKey)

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

func TestFoldersUpsertPathRule(t *testing.T) {
	outside := wittypes.ErrorInvalid{Value: "invalid: folder path lies outside the Space root and the allocated directories"}
	tests := []struct {
		name    string
		path    string
		arrange []func(*world)
		want    wittypes.Error
	}{
		{name: "inside the Space root", path: "/work/a"},
		{name: "the Space root itself", path: "/work"},
		{name: "inside an allocated directory", path: allocated + "/sub"},
		{name: "the allocated directory", path: allocated},
		{name: "outside both", path: "/etc/passwd", want: outside},
		{name: "a sibling sharing the root prefix", path: "/workshop", want: outside},
		{name: "dot dot out of the root", path: "/work/../etc", want: outside},
		{
			name:    "an allocation under a linked home",
			path:    allocated + "/sub",
			arrange: []func(*world){withResolves(map[string]string{crowbarHome: "/data/crowbar"})},
		},
		{
			name:    "an allocation under a linked parent of the home",
			path:    allocated + "/sub",
			arrange: []func(*world){withResolves(map[string]string{"/home/u": "/data/u"})},
		},
		{
			name:    "an allocation directory swapped for a link under a linked home",
			path:    allocated + "/sub",
			arrange: []func(*world){withResolves(map[string]string{crowbarHome: "/data/crowbar", allocated: "/etc"})},
			want:    outside,
		},
		{
			name: "an allocation directory swapped for a dangling link",
			path: allocated + "/sub",
			arrange: []func(*world){
				withResolves(map[string]string{crowbarHome: crowbarHome}),
				withLinks(map[string]string{allocated: "/etc/later"}),
			},
			want: outside,
		},
		{
			name: "a sibling of the linked home sharing its name prefix",
			path: "/data/crowbar-other/wt",
			arrange: []func(*world){
				withResolves(map[string]string{crowbarHome: "/data/crowbar"}),
				withAllocated(crowbarHome + "-other/wt"),
			},
			want: outside,
		},
		{name: "relative", path: "work/a", want: wittypes.ErrorInvalid{Value: "invalid: folder path must be absolute"}},
		{
			name:    "a symlink inside the root pointing out",
			path:    "/work/link/x",
			arrange: []func(*world){withResolves(map[string]string{"/work/link": "/etc"})},
			want:    outside,
		},
		{
			name:    "a symlink pointing from outside into the root",
			path:    "/tmp/in/x",
			arrange: []func(*world){withResolves(map[string]string{"/tmp/in": "/work/deep"})},
		},
		{
			name:    "an unchanged path is not checked again",
			path:    "/etc/kept",
			arrange: []func(*world){withFolders(storedFolder(repoKey, "/etc/kept", folder.Ready(), ""))},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld().arrange(tt.arrange...)

			result, err := w.api().Upsert(w.userCtx(t), readySpec(repoKey, tt.path), nil)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.want, result.Err)
		})
	}
}
