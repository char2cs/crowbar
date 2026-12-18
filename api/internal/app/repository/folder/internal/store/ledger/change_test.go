package ledger_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/internal/spy"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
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
	f spy.Fixture,
) (
	names []string,
) {
	t.Helper()
	for _, fact := range f.Facts(t) {
		names = append(names, nameOf(t, fact))
	}
	return names
}

func TestProject_WritesOneFactPerFolderChange(t *testing.T) {
	first := spy.UserFolder(t, "first")
	second := spy.UserFolder(t, "second")
	renamed := second
	renamed.Style.Label = "renamed"
	renamed.Rev = 2
	patterned := spy.AggregateOf(t, first)
	patterned.Ignore = map[string][]string{"first": {"dist"}}
	for _, tc := range []struct {
		name   string
		before ledger.Aggregate
		after  ledger.Aggregate
		want   []string
	}{
		{"created", ledger.NewAggregate(spy.TestSpace), spy.AggregateOf(t, first), []string{"folder.created"}},
		{"changed", spy.AggregateOf(t, second), spy.AggregateOf(t, renamed), []string{"folder.changed"}},
		{"patterns changed", spy.AggregateOf(t, first), patterned, []string{"folder.changed"}},
		{"deleted", spy.AggregateOf(t, first), ledger.NewAggregate(spy.TestSpace), []string{"folder.deleted"}},
		{"unchanged", spy.AggregateOf(t, first), spy.AggregateOf(t, first), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := spy.Open(t)

			require.NoError(t, f.Project(t, tc.before, tc.after, 2))

			assert.Equal(t, tc.want, factNames(t, f))
		})
	}
}
