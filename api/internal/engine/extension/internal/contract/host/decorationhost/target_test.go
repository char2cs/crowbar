package decorationhost_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/decorationhost/decorationtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/foldertest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost/storagetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestDecorationsTargetKinds(t *testing.T) {
	tests := []struct {
		name    string
		target  runtime.Target
		surface string
		items   []runtime.Decoration
		want    subject.Target
		failed  bool
	}{
		{name: "folder", target: runtime.TargetFolder{Value: "f"}, surface: "row.subtitle", items: []runtime.Decoration{subtitle("x")}, want: subject.Target{Kind: subject.TargetFolder, ID: "f"}},
		{name: "thread", target: runtime.TargetThread{Value: "t"}, surface: "row.subtitle", items: []runtime.Decoration{subtitle("x")}, want: subject.Target{Kind: subject.TargetThread, ID: "t"}},
		{name: "space", target: runtime.TargetSpace{Value: "s"}, surface: "row.subtitle", items: []runtime.Decoration{subtitle("x")}, want: subject.Target{Kind: subject.TargetSpace, ID: "s"}},
		{name: "file in the call's space", target: fileTarget("/a"), surface: "row.badges", items: badge(runtime.Badge{Text: foldertest.Ptr("M")}), want: subject.Target{Kind: subject.TargetFile, ID: "/a"}},
		{name: "file in another space", target: runtime.TargetFile{Value: runtime.Tuple2[string, string]{F0: "other", F1: "/a"}}, surface: "row.badges", items: badge(runtime.Badge{Text: foldertest.Ptr("M")}), failed: true},
		{name: "unknown shape", surface: "row.subtitle", items: []runtime.Decoration{subtitle("x")}, failed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := decorationtest.NewDecorationRig()

			result, err := rig.Imports.Set(storagetest.CallContext(), tt.target, tt.surface, tt.items)

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
			require.Equal(t, !tt.failed, len(rig.Store.Items) == 1)
			require.Equal(t, tt.want, firstKey(rig.Store.Items).Target)
		})
	}
}

func firstKey(
	items map[subject.Key][]facet.Item,
) (
	key subject.Key,
) {
	for stored := range items {
		return stored
	}
	return key
}
