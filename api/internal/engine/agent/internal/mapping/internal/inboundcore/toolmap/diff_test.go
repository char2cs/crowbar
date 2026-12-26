package toolmap_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore/toolmap"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/mapwalk"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/payload"

	modelcanonical "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestParse_AToolCarriesItsChangedFilesAsOneUnifiedDiff(t *testing.T) {
	d := &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{
		descriptor.HookToolPost: {
			In: descriptor.WireRef{"tool"},
			DiffFiles: &descriptor.DiffFilesSpec{
				Items: "changes", Path: "path", Diff: "diff", Kind: "kind",
				Whole: map[string]string{"create": descriptor.DiffAdded, "remove": descriptor.DiffDeleted},
			},
		},
	}}
	d.Runtime.Hooks.Format = "json"
	body := `{"changes":[
		{"path":"/new.txt","kind":"create","diff":"one\ntwo\n"},
		{"path":"/gone.txt","kind":"remove","diff":"bye"},
		{"path":"/edit.txt","kind":"update","diff":"@@ -1 +1 @@\n-a\n+b"},
		{"path":"","kind":"update","diff":"skipped"}]}`

	ev, err := parse(d, descriptor.HookToolPost, []byte(body))

	require.NoError(t, err)
	assert.Equal(t, "--- /dev/null\n+++ b/new.txt\n@@ -0,0 +1,2 @@\n+one\n+two\n\n"+
		"--- a/gone.txt\n+++ /dev/null\n@@ -1 +0,0 @@\n-bye\n\n"+
		"--- a/edit.txt\n+++ b/edit.txt\n@@ -1 +1 @@\n-a\n+b\n", ev.Tool.Diff)
}

func parse(
	d *descriptor.Descriptor,
	canonical string,
	raw []byte,
) (
	event modelcanonical.Event,
	err error,
) {
	var decoded map[string]any
	if err = json.Unmarshal(raw, &decoded); err != nil {
		return modelcanonical.Event{}, err
	}
	fields, declared := d.EventFieldsFor(canonical, descriptor.ChannelHooks)
	if !declared {
		return modelcanonical.Event{}, errors.New("undeclared event")
	}
	source := payload.Payload[descriptor.Expr]{
		Canonical: canonical,
		Fields:    fields,
		Decoded:   decoded,
		Resolve:   resolveForTest,
	}
	specs := toolmap.Specs{
		Status:     d.EventStatusMap(canonical),
		Kinds:      d.EventKindMap(canonical),
		ShellKinds: d.EventShellKindMap(canonical),
		Locations:  d.EventLocations(canonical),
		DiffFiles:  d.EventDiffFiles(canonical),
		Patch:      d.EventPatch(canonical),
	}
	return modelcanonical.Event{Tool: toolmap.BuildTool(source, specs)}, nil
}

func resolveForTest(
	doc map[string]any,
	expr descriptor.Expr,
) (
	value any,
	found bool,
) {
	for _, branch := range expr {
		candidate, ok := mapwalk.Walk(doc, branch.Source())
		if !ok {
			continue
		}
		if !emptyForTest(candidate) {
			return candidate, true
		}
		if !found {
			value, found = candidate, true
		}
	}
	return value, found
}

func emptyForTest(value any) bool {
	text, isText := value.(string)
	if isText {
		return text == ""
	}
	return value == nil
}
