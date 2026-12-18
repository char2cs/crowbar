package tool_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

const objectSchema = `{"type":"object","properties":{"name":{"type":"string"}},"required":["name"]}`

func sourceNamed(name string) tool.Source {
	return tool.Source{Name: name, Description: "does " + name, Schema: []byte(objectSchema)}
}

func TestBuildAccepts(t *testing.T) {
	sources := []tool.Source{
		{Name: "get_review_scope", Description: "Scope.", Schema: []byte(objectSchema), ReadOnly: true},
		{Name: "branch_out", Description: "Branch\u202e out\x00.", Schema: []byte(`{"type":"object"}`)},
	}

	got, err := tool.Build("git", sources)

	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "get_review_scope", got[0].Name)
	assert.True(t, got[0].ReadOnly)
	assert.JSONEq(t, objectSchema, string(got[0].Schema))
	assert.Equal(t, "Branch out.", got[1].Description)
	assert.False(t, got[1].ReadOnly)
}

func TestBuildAcceptsNone(t *testing.T) {
	got, err := tool.Build("git", nil)

	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestBuildDoesNotShareSchemaMemory(t *testing.T) {
	schema := []byte(`{"type":"object"}`)

	got, err := tool.Build("git", []tool.Source{{Name: "a", Description: "d", Schema: schema}})
	require.NoError(t, err)
	schema[2] = 'X'

	assert.JSONEq(t, `{"type":"object"}`, string(got[0].Schema))
}

func TestBuildRejects(t *testing.T) {
	tooMany := make([]tool.Source, 0, ceiling.MaxToolsPerExtension+1)
	for index := range ceiling.MaxToolsPerExtension + 1 {
		tooMany = append(tooMany, sourceNamed(fmt.Sprintf("t%d", index)))
	}
	longName := strings.Repeat("n", ceiling.MaxToolIDLength-len("git")+1)
	longDescription := strings.Repeat("d", ceiling.MaxToolDescription+1)
	padding := strings.Repeat(" ", ceiling.MaxToolSchema)
	tests := []struct {
		name    string
		id      string
		sources []tool.Source
		reason  string
	}{
		{name: "too many tools", id: "git", sources: tooMany, reason: "tool count"},
		{name: "empty name", id: "git", sources: []tool.Source{sourceNamed("")}, reason: "name is empty"},
		{name: "id and name too long", id: "git", sources: []tool.Source{sourceNamed(longName)}, reason: "together exceed"},
		{
			name:    "duplicate name",
			id:      "git",
			sources: []tool.Source{sourceNamed("a"), sourceNamed("a")},
			reason:  "declared twice",
		},
		{
			name:    "description too long",
			id:      "git",
			sources: []tool.Source{{Name: "a", Description: longDescription, Schema: []byte(objectSchema)}},
			reason:  "description exceeds",
		},
		{
			name:    "schema too long",
			id:      "git",
			sources: []tool.Source{{Name: "a", Description: "d", Schema: []byte(objectSchema + padding)}},
			reason:  "schema exceeds",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tool.Build(tt.id, tt.sources)

			require.ErrorIs(t, err, fault.ErrInvalid)
			require.ErrorContains(t, err, tt.reason)
			assert.Nil(t, got)
		})
	}
}

func TestBuildAcceptsLongestName(t *testing.T) {
	name := strings.Repeat("n", ceiling.MaxToolIDLength-len("git"))

	_, err := tool.Build("git", []tool.Source{sourceNamed(name)})

	require.NoError(t, err)
}

func FuzzBuild(f *testing.F) {
	f.Add("scope", "Reads the scope.", []byte(objectSchema))
	f.Add("a\x00", "x\u202e\U000E0041", []byte(`{"type":["string","null"]}`))
	f.Add("", "", []byte(`[`))
	f.Fuzz(func(
		t *testing.T,
		name string,
		description string,
		schema []byte,
	) {
		got, err := tool.Build("git", []tool.Source{{Name: name, Description: description, Schema: schema}})
		if err != nil {
			require.ErrorIs(t, err, fault.ErrInvalid)
			return
		}
		require.Len(t, got, 1)
		assert.Equal(t, tool.Sanitise(description), got[0].Description)
	})
}
