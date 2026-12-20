package toolmap_test

import (
	"testing"

	modelcanonical "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore"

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
	payload := `{"changes":[
		{"path":"/new.txt","kind":"create","diff":"one\ntwo\n"},
		{"path":"/gone.txt","kind":"remove","diff":"bye"},
		{"path":"/edit.txt","kind":"update","diff":"@@ -1 +1 @@\n-a\n+b"},
		{"path":"","kind":"update","diff":"skipped"}]}`

	ev, err := parse(d, descriptor.HookToolPost, []byte(payload))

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
	modelcanonical.Event,
	error,
) {
	return parseOn(d, canonical, raw, descriptor.ChannelHooks)
}

func parseOn(
	d *descriptor.Descriptor,
	canonical string,
	raw []byte,
	channel descriptor.Channel,
) (
	modelcanonical.Event,
	error,
) {
	return inboundcore.NewCore(d, noOrigin{}).Parse(canonical, raw, channel)
}

type noOrigin struct{}

func (noOrigin) MatchInjectedPrompt(string) (
	descriptor.InjectedPromptSpec,
	bool,
) {
	return descriptor.InjectedPromptSpec{}, false
}
