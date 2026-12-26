package semtok_test

import (
	"cmp"
	"encoding/json"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/semtok"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/semtok/internal/shape"
)

func rustLikeSupport(t *testing.T) semtok.Support {
	t.Helper()
	return supportWithLegend(t, []string{"variable", "lifetime", "unknownThing"}, []string{"static", "constant", "local"})
}

func TestRemapRewritesOnlyTypeAndModifierSlots(t *testing.T) {
	support := rustLikeSupport(t)
	data := []uint32{
		1, 2, 3, 0, 0b011,
		0, 4, 5, 1, 0b100,
		2, 0, 1, 2, 0,
		0, 1, 1, 9, 0b1000,
	}
	want := []uint32{
		1, 2, 3, 8, 1<<3 | 1<<0,
		0, 4, 5, 6, 0,
		2, 0, 1, 26, 0,
		0, 1, 1, 26, 0,
	}
	assert.Equal(t, want, remapData(t, support, data))
}

func TestRemapShapesTheWireResult(t *testing.T) {
	support := rustLikeSupport(t)
	cases := []struct {
		name string
		in   string
		want string
	}{
		{name: "null is passed as nothing", in: `null`, want: ``},
		{name: "full tokens keep their result id", in: `{"resultId":"7","data":[0,1,2,1,0]}`, want: `{"resultId":"7","data":[0,1,2,6,0]}`},
		{name: "missing data becomes empty", in: `{"data":null}`, want: `{"data":[]}`},
		{
			name: "delta edits are remapped in place",
			in:   `{"resultId":"8","edits":[{"start":3,"deleteCount":1,"data":[1]}]}`,
			want: `{"resultId":"8","edits":[{"start":3,"deleteCount":1,"data":[6]}]}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := support.Remap(json.RawMessage(tc.in))
			require.NoError(t, err)
			assert.Equal(t, tc.want, string(got))
		})
	}
}

func TestRemapRejectsMalformedResults(t *testing.T) {
	_, err := rustLikeSupport(t).Remap(json.RawMessage(`{`))
	assert.Error(t, err)
}

func TestRemapDeltaCommutesWithApplyingTheEdits(t *testing.T) {
	cases := []struct {
		name  string
		old   []uint32
		edits []shape.Edit
	}{
		{
			name: "single edit",
			old: []uint32{
				0, 0, 3, 0, 1,
				1, 2, 4, 1, 2,
				1, 0, 2, 0, 0,
			},
			edits: []shape.Edit{{Start: 7, DeleteCount: 4, Data: []uint32{9, 0, 0, 2}}},
		},
		{
			name: "multiple edits use the shifted offset",
			old:  alternating(20),
			edits: []shape.Edit{
				{Start: 15, DeleteCount: 5, Data: []uint32{1, 1, 1, 1, 1}},
				{Start: 0, DeleteCount: 0, Data: []uint32{0, 0, 1, 0, 1}},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			support := rustLikeSupport(t)
			newFull := apply(tc.old, tc.edits)

			canonicalOld := remapData(t, support, tc.old)
			canonicalEdits := remapEdits(t, support, tc.edits)

			assert.Equal(t, remapData(t, support, newFull), apply(canonicalOld, canonicalEdits))
		})
	}
}

func TestRemapDeltaRejectsEditsThatMoveKeptTokensOffTheirSlots(t *testing.T) {
	support := rustLikeSupport(t)
	raw, err := json.Marshal(shape.Delta{Edits: []shape.Edit{
		{Start: 0, DeleteCount: 0, Data: []uint32{1, 2}},
		{Start: 10, DeleteCount: 2},
	}})
	require.NoError(t, err)
	_, err = support.Remap(raw)
	assert.ErrorIs(t, err, semtok.ErrMisalignedDelta)
}

func remapData(
	t *testing.T,
	support semtok.Support,
	data []uint32,
) []uint32 {
	t.Helper()
	raw, err := json.Marshal(shape.Tokens{Data: data})
	require.NoError(t, err)
	out, err := support.Remap(raw)
	require.NoError(t, err)
	var got shape.Tokens
	require.NoError(t, json.Unmarshal(out, &got))
	return got.Data
}

func remapEdits(
	t *testing.T,
	support semtok.Support,
	edits []shape.Edit,
) []shape.Edit {
	t.Helper()
	raw, err := json.Marshal(shape.Delta{Edits: edits})
	require.NoError(t, err)
	out, err := support.Remap(raw)
	require.NoError(t, err)
	var got shape.Delta
	require.NoError(t, json.Unmarshal(out, &got))
	return got.Edits
}

func alternating(
	count int,
) (out []uint32) {
	out = make([]uint32, count)
	for i := range out {
		out[i] = uint32(i % 2)
	}
	return out
}

func compareByStart(
	a shape.Edit,
	b shape.Edit,
) int {
	return cmp.Compare(a.Start, b.Start)
}

func apply(
	old []uint32,
	edits []shape.Edit,
) []uint32 {
	sorted := slices.Clone(edits)
	slices.SortStableFunc(sorted, compareByStart)
	var out []uint32
	pos := uint32(0)
	for _, edit := range sorted {
		out = append(out, old[pos:edit.Start]...)
		out = append(out, edit.Data...)
		pos = edit.Start + edit.DeleteCount
	}
	return append(out, old[pos:]...)
}

func supportWithLegend(
	t *testing.T,
	types []string,
	modifiers []string,
) semtok.Support {
	t.Helper()
	raw, err := json.Marshal(map[string]any{
		"semanticTokensProvider": map[string]any{
			"legend": map[string]any{"tokenTypes": types, "tokenModifiers": modifiers},
			"full":   true,
		},
	})
	require.NoError(t, err)
	return semtok.FromCapabilities(raw)
}
