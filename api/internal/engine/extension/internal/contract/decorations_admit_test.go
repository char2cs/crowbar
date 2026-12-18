package contract_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func fileTarget(
	path string,
) wit.Target {
	return wit.TargetFile{Value: wit.Tuple2[string, string]{F0: "space-1", F1: path}}
}

func badge(
	value wit.Badge,
) []wit.Decoration {
	return []wit.Decoration{wit.DecorationBadge{Value: value}}
}

func TestDecorationsAdmitRules(t *testing.T) {
	dim := wit.Badge{Tone: wit.ToneMuted}
	tests := []struct {
		name      string
		target    wit.Target
		items     []wit.Decoration
		want      wit.Error
		uncovered bool
		surface   string
	}{
		{surface: "row.badges", name: "a lead badge on an owned folder", target: wit.TargetFolder{Value: "repo-1"}, items: badge(wit.Badge{Lead: true, Icon: ptr("lock")})},
		{surface: "row.badges", name: "a lead badge on a folder it does not own is invalid", target: wit.TargetFolder{Value: "user-folder"}, items: badge(wit.Badge{Lead: true, Icon: ptr("lock")}), want: wit.ErrorInvalid{Value: "a lead badge needs a folder this extension owns"}},
		{surface: "row.badges", name: "a lead badge on a thread is invalid", target: wit.TargetThread{Value: "t1"}, items: badge(wit.Badge{Lead: true, Icon: ptr("lock")}), want: wit.ErrorInvalid{Value: "a lead badge needs a folder this extension owns"}},
		{surface: "row.badges", name: "a dimming badge on a file under a covered owned path", target: fileTarget("/src/crowbar/node_modules/a.js"), items: badge(dim)},
		{surface: "row.badges", name: "a dimming badge on a file outside every owned path is refused", target: fileTarget("/elsewhere/a.js"), items: badge(dim), want: wit.ErrorDenied{Value: wit.DenialRefused{Value: "a dimming badge needs a file under an owned folder with an allocated or granted path"}}},
		{surface: "row.badges", name: "a dimming badge under an owned folder nothing covers is refused", target: fileTarget("/src/crowbar/a.js"), items: badge(dim), uncovered: true, want: wit.ErrorDenied{Value: wit.DenialRefused{Value: "a dimming badge needs a file under an owned folder with an allocated or granted path"}}},
		{surface: "row.badges", name: "a text badge on any file needs no path", target: fileTarget("/elsewhere/a.js"), items: badge(wit.Badge{Text: ptr("M")})},
		{surface: "row.badges", name: "a muted badge on a folder is plain", target: wit.TargetFolder{Value: "repo-1"}, items: badge(dim)},
		{surface: "row.subtitle", name: "one of its own panels", target: wit.TargetPanel{Value: "changes"}, items: []wit.Decoration{subtitle("x")}},
		{surface: "row.subtitle", name: "someone else's panel is invalid", target: wit.TargetPanel{Value: "foreign"}, items: []wit.Decoration{subtitle("x")}, want: wit.ErrorInvalid{Value: "panel foreign is not one of this extension's panels"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newDecorationRig()
			rig.cover.paths["/src/crowbar"] = !tt.uncovered

			result, err := rig.imports.Set(callContext(), tt.target, tt.surface, tt.items)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.want, result.Err)
		})
	}
}
