package vocabulary_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/runtimespec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/task"
)

func TestRichMappings_RejectUnknownCanonicalValuesAndIncompleteLocations(t *testing.T) {
	for _, tc := range []struct {
		name  string
		event event.Spec
		want  string
	}{
		{"tool kind", event.Spec{KindMap: map[string]string{"x": "codexThing"}}, "kind_map"},
		{"tool status", event.Spec{StatusMap: map[string]string{"x": "maybe"}}, "status_map"},
		{"locations", event.Spec{Locations: &payload.LocationsSpec{Items: "item.changes"}}, "items and path"},
		{"diff files", event.Spec{DiffFiles: &payload.DiffFilesSpec{Items: "item.changes"}}, "items, path and diff"},
		{"patch", event.Spec{Patch: &payload.PatchSpec{Items: "response.hunks"}}, "items, old_start, new_start and lines"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := valid()
			d.Events[runtimespec.HookToolPost] = tc.event
			err := rule.Apply(d)
			require.ErrorIs(t, err, text.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}

func TestPatch_AUnifiedSourceStandsAloneOrNotAtAll(t *testing.T) {
	for _, tc := range []struct {
		name  string
		patch payload.PatchSpec
		want  string
	}{
		{"alone", payload.PatchSpec{Unified: "result.diff"}, ""},
		{"beside hunks", payload.PatchSpec{Unified: "result.diff", Items: "result.hunks"}, "unified excludes"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := valid()
			d.Events[runtimespec.HookToolPost] = event.Spec{Patch: &tc.patch}
			expectApply(t, d, tc.want)
		})
	}
}

func TestRichMappings_AnEventMayOnlyMapOntoCrowbarsOwnVocabulary(t *testing.T) {
	for _, tc := range []struct {
		name  string
		event event.Spec
		want  string
	}{
		{"known kind", event.Spec{KindMap: map[string]string{"sh": "execute"}}, ""},
		{"unknown kind", event.Spec{KindMap: map[string]string{"sh": "teleport"}}, "unknown canonical kind"},
		{"unknown shell kind", event.Spec{ShellKindMap: map[string]string{"x": "daemon"}}, "unknown shell kind"},
		{"unknown status", event.Spec{StatusMap: map[string]string{"x": "dormant"}}, "unknown canonical status"},
		{"locations need items and path", event.Spec{Locations: &payload.LocationsSpec{Items: "a"}}, "items and path are required"},
		{"diff files need items path and diff", event.Spec{DiffFiles: &payload.DiffFilesSpec{Items: "a"}}, "items, path and diff are required"},
		{"whole needs a kind", event.Spec{DiffFiles: &payload.DiffFilesSpec{
			Items: "a", Path: "p", Diff: "d", Whole: map[string]string{"new": payload.DiffAdded},
		}}, "whole needs kind"},
		{"whole names a known whole-file kind", event.Spec{DiffFiles: &payload.DiffFilesSpec{
			Items: "a", Path: "p", Diff: "d", Kind: "k", Whole: map[string]string{"new": "renamed"},
		}}, "neither"},
		{"complete diff files", event.Spec{DiffFiles: &payload.DiffFilesSpec{
			Items: "a", Path: "p", Diff: "d", Kind: "k", Whole: map[string]string{"new": payload.DiffAdded},
		}}, ""},
		{"hunks need every part", event.Spec{Patch: &payload.PatchSpec{Items: "h"}}, "are required"},
		{"running tasks need items and id", event.Spec{RunningTasks: &task.RunningTasksSpec{Items: "t"}}, "items and id are required"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := valid()
			d.Events[runtimespec.HookToolPost] = tc.event
			expectApply(t, d, tc.want)
		})
	}
}

func TestRichMappings_AFailedTurnMapsOnlyOntoFailureKinds(t *testing.T) {
	d := valid()
	d.Events[runtimespec.HookTurnFailed] = event.Spec{StatusMap: map[string]string{"x": "completed"}}

	err := rule.Apply(d)

	require.ErrorIs(t, err, text.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "unknown failure kind")
}

func expectApply(
	t *testing.T,
	d *spec.Descriptor,
	want string,
) {
	t.Helper()
	err := rule.Apply(d)
	if want == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, text.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), want)
}
