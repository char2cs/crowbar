package store_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
)

func nameOf(
	t *testing.T,
	raw string,
) string {
	t.Helper()
	var decoded struct {
		Name string `json:"name"`
	}
	require.NoError(t, json.Unmarshal([]byte(raw), &decoded))
	return decoded.Name
}

func factNames(
	t *testing.T,
	f fixture,
) (
	names []string,
) {
	t.Helper()
	for _, fact := range f.facts(t) {
		names = append(names, nameOf(t, fact))
	}
	return names
}

func TestProject_WritesOneFactPerFolderChange(t *testing.T) {
	first := userFolder(t, "first")
	second := userFolder(t, "second")
	renamed := second
	renamed.Style.Label = "renamed"
	renamed.Rev = 2
	patterned := aggregateOf(t, first)
	patterned.Ignore = map[string][]string{"first": {"dist"}}
	for _, tc := range []struct {
		name   string
		before store.Aggregate
		after  store.Aggregate
		want   []string
	}{
		{"created", store.NewAggregate(testSpace), aggregateOf(t, first), []string{"folder.created"}},
		{"changed", aggregateOf(t, second), aggregateOf(t, renamed), []string{"folder.changed"}},
		{"patterns changed", aggregateOf(t, first), patterned, []string{"folder.changed"}},
		{"deleted", aggregateOf(t, first), store.NewAggregate(testSpace), []string{"folder.deleted"}},
		{"unchanged", aggregateOf(t, first), aggregateOf(t, first), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := open(t)

			require.NoError(t, f.project(t, tc.before, tc.after, 2))

			assert.Equal(t, tc.want, factNames(t, f))
		})
	}
}
