package contract_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestDecorationsTargetKinds(t *testing.T) {
	tests := []struct {
		name    string
		target  runtime.Target
		surface string
		items   []runtime.Decoration
		want    decoration.Target
		failed  bool
	}{
		{name: "folder", target: runtime.TargetFolder{Value: "f"}, surface: "row.subtitle", items: []runtime.Decoration{subtitle("x")}, want: decoration.Target{Kind: decoration.TargetFolder, ID: "f"}},
		{name: "thread", target: runtime.TargetThread{Value: "t"}, surface: "row.subtitle", items: []runtime.Decoration{subtitle("x")}, want: decoration.Target{Kind: decoration.TargetThread, ID: "t"}},
		{name: "space", target: runtime.TargetSpace{Value: "s"}, surface: "row.subtitle", items: []runtime.Decoration{subtitle("x")}, want: decoration.Target{Kind: decoration.TargetSpace, ID: "s"}},
		{name: "file in the call's space", target: fileTarget("/a"), surface: "row.badges", items: badge(runtime.Badge{Text: ptr("M")}), want: decoration.Target{Kind: decoration.TargetFile, ID: "/a"}},
		{name: "file in another space", target: runtime.TargetFile{Value: runtime.Tuple2[string, string]{F0: "other", F1: "/a"}}, surface: "row.badges", items: badge(runtime.Badge{Text: ptr("M")}), failed: true},
		{name: "unknown shape", surface: "row.subtitle", items: []runtime.Decoration{subtitle("x")}, failed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newDecorationRig()

			result, err := rig.imports.Set(callContext(), tt.target, tt.surface, tt.items)

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
			require.Equal(t, !tt.failed, len(rig.store.items) == 1)
			require.Equal(t, tt.want, firstKey(rig.store).Target)
		})
	}
}

func firstKey(
	store *memoryDecorations,
) (
	key decoration.Key,
) {
	for stored := range store.items {
		return stored
	}
	return key
}
