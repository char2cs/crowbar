package rule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestRichMappings_RejectUnknownCanonicalValuesAndIncompleteLocations(t *testing.T) {
	for _, tc := range []struct {
		name  string
		event spec.EventSpec
		want  string
	}{
		{"tool kind", spec.EventSpec{KindMap: map[string]string{"x": "codexThing"}}, "kind_map"},
		{"tool status", spec.EventSpec{StatusMap: map[string]string{"x": "maybe"}}, "status_map"},
		{"locations", spec.EventSpec{Locations: &spec.LocationsSpec{Items: "item.changes"}}, "items and path"},
		{"diff files", spec.EventSpec{DiffFiles: &spec.DiffFilesSpec{Items: "item.changes"}}, "items, path and diff"},
		{"patch", spec.EventSpec{Patch: &spec.PatchSpec{Items: "response.hunks"}}, "items, old_start, new_start and lines"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := valid()
			d.Events[spec.HookToolPost] = tc.event
			err := rule.Apply(d)
			require.ErrorIs(t, err, rule.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}

func TestPatch_AUnifiedSourceStandsAloneOrNotAtAll(t *testing.T) {
	for _, tc := range []struct {
		name  string
		patch spec.PatchSpec
		want  string
	}{
		{"alone", spec.PatchSpec{Unified: "result.diff"}, ""},
		{"beside hunks", spec.PatchSpec{Unified: "result.diff", Items: "result.hunks"}, "unified excludes"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := valid()
			d.Events[spec.HookToolPost] = spec.EventSpec{Patch: &tc.patch}
			expectApply(t, d, tc.want)
		})
	}
}

func TestRichMappings_AnEventMayOnlyMapOntoCrowbarsOwnVocabulary(t *testing.T) {
	for _, tc := range []struct {
		name  string
		event spec.EventSpec
		want  string
	}{
		{"known kind", spec.EventSpec{KindMap: map[string]string{"sh": "execute"}}, ""},
		{"unknown kind", spec.EventSpec{KindMap: map[string]string{"sh": "teleport"}}, "unknown canonical kind"},
		{"unknown shell kind", spec.EventSpec{ShellKindMap: map[string]string{"x": "daemon"}}, "unknown shell kind"},
		{"unknown status", spec.EventSpec{StatusMap: map[string]string{"x": "dormant"}}, "unknown canonical status"},
		{"locations need items and path", spec.EventSpec{Locations: &spec.LocationsSpec{Items: "a"}}, "items and path are required"},
		{"diff files need items path and diff", spec.EventSpec{DiffFiles: &spec.DiffFilesSpec{Items: "a"}}, "items, path and diff are required"},
		{"whole needs a kind", spec.EventSpec{DiffFiles: &spec.DiffFilesSpec{
			Items: "a", Path: "p", Diff: "d", Whole: map[string]string{"new": spec.DiffAdded},
		}}, "whole needs kind"},
		{"whole names a known whole-file kind", spec.EventSpec{DiffFiles: &spec.DiffFilesSpec{
			Items: "a", Path: "p", Diff: "d", Kind: "k", Whole: map[string]string{"new": "renamed"},
		}}, "neither"},
		{"complete diff files", spec.EventSpec{DiffFiles: &spec.DiffFilesSpec{
			Items: "a", Path: "p", Diff: "d", Kind: "k", Whole: map[string]string{"new": spec.DiffAdded},
		}}, ""},
		{"hunks need every part", spec.EventSpec{Patch: &spec.PatchSpec{Items: "h"}}, "are required"},
		{"running tasks need items and id", spec.EventSpec{RunningTasks: &spec.RunningTasksSpec{Items: "t"}}, "items and id are required"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := valid()
			d.Events[spec.HookToolPost] = tc.event
			expectApply(t, d, tc.want)
		})
	}
}

func TestRichMappings_AFailedTurnMapsOnlyOntoFailureKinds(t *testing.T) {
	d := valid()
	d.Events[spec.HookTurnFailed] = spec.EventSpec{StatusMap: map[string]string{"x": "completed"}}

	err := rule.Apply(d)

	require.ErrorIs(t, err, rule.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "unknown failure kind")
}
