package toolmap_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func unifiedPatch(
	t *testing.T,
	payload string,
) []tool.PatchHunk {
	t.Helper()
	d := probeDescriptor(map[string]map[string]string{descriptor.HookToolPost: {"tool_id": "id"}})
	event := d.Events[descriptor.HookToolPost]
	event.Patch = &descriptor.PatchSpec{Unified: "res.diff"}
	d.Events[descriptor.HookToolPost] = event

	ev, err := parse(d, descriptor.HookToolPost, []byte(payload))

	require.NoError(t, err)
	return ev.Tool.Patch
}

func TestParse_ToolEventCarriesTheMappedPatchHunks(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{descriptor.HookToolPost: {"tool_id": "id"}})
	event := d.Events[descriptor.HookToolPost]
	event.Patch = &descriptor.PatchSpec{Items: "res.hunks", OldStart: "os", NewStart: "ns", Lines: "lines"}
	d.Events[descriptor.HookToolPost] = event

	ev, err := parse(d, descriptor.HookToolPost, []byte(
		`{"id":"t1","res":{"hunks":[{"os":8,"ns":9,"lines":[" a","-b","+c"]},{"os":30,"ns":31,"lines":["-d"]}]}}`,
	))

	require.NoError(t, err)
	require.NotNil(t, ev.Tool)
	assert.Equal(t, []tool.PatchHunk{
		{OldStart: 8, NewStart: 9, Lines: []string{" a", "-b", "+c"}},
		{OldStart: 30, NewStart: 31, Lines: []string{"-d"}},
	}, ev.Tool.Patch)
}

func TestParse_AUnifiedDiffStringBecomesHunksWithTheirRealLineNumbers(t *testing.T) {
	got := unifiedPatch(t, `{"id":"t1","res":{"diff":"diff --git a/f b/f\n--- a/f\n+++ b/f\n@@ -8,3 +9,3 @@ func x()\n a\n-b\n+c\n@@ -30 +31,2 @@\n-d\n+e\n+f\n\\ No newline at end of file\n"}}`)

	assert.Equal(t, []tool.PatchHunk{
		{OldStart: 8, NewStart: 9, Lines: []string{" a", "-b", "+c"}},
		{OldStart: 30, NewStart: 31, Lines: []string{"-d", "+e", "+f"}},
	}, got)
}

func TestParse_AUnifiedDiffWithNoHunkIsNoPatch(t *testing.T) {
	assert.Empty(t, unifiedPatch(t, `{"id":"t1","res":{"diff":"--- a/f\n+++ b/f\n"}}`))
	assert.Empty(t, unifiedPatch(t, `{"id":"t1","res":{}}`))
}

func probeDescriptor(
	events map[string]map[string]string,
	require_ ...string,
) (d *descriptor.Descriptor) {
	d = &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{}}
	d.Runtime.Hooks.Format = "json"
	d.Runtime.Hooks.RequirePayloadFields = require_
	for canonical, fields := range events {
		d.Events[canonical] = descriptor.EventSpec{In: descriptor.WireRef{canonical}, Map: fieldMap(fields)}
	}
	return d
}

func fieldMap(fields map[string]string) (out descriptor.FieldMap) {
	out = make(descriptor.FieldMap, len(fields))
	for k, v := range fields {
		out[k] = descriptor.Paths(v)
	}
	return out
}
