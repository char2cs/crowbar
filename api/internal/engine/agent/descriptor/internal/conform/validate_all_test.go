package conform_test

import (
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
)

const blockedDescriptor = "id: acme\nspawn:\n  cmd: acme\n"

var errCatalogDown = errors.New("catalog down")

type memoryCatalog struct {
	embedded  map[string][]byte
	overrides map[string][]byte
	listErr   error
}

func (c memoryCatalog) Sources() (
	sources []report.Source,
	err error,
) {
	if c.listErr != nil {
		return nil, c.listErr
	}
	ids := map[string]struct{}{}
	for id := range c.embedded {
		ids[id] = struct{}{}
	}
	for id := range c.overrides {
		ids[id] = struct{}{}
	}
	sources = make([]report.Source, 0, len(ids))
	for _, id := range slices.Sorted(maps.Keys(ids)) {
		source, _ := c.sourceFor(id)
		sources = append(sources, source)
	}
	return sources, nil
}

func (c memoryCatalog) sourceFor(
	id string,
) (
	report.Source,
	bool,
) {
	if raw, ok := c.overrides[id]; ok {
		return report.Source{ID: id, Path: "overrides/" + id + ".yaml", Raw: raw}, true
	}
	return c.EmbeddedSource(id)
}

func (c memoryCatalog) EmbeddedSource(id string) (
	report.Source,
	bool,
) {
	raw, ok := c.embedded[id]
	return report.Source{ID: id, Raw: raw}, ok
}

func (c memoryCatalog) Custom(id string) bool {
	_, added := c.overrides[id]
	_, shipped := c.embedded[id]
	return added && !shipped
}

func cleanDescriptor(id string) []byte {
	doc := strings.Replace(string(complete("")), "events:\n", "events:\n  permission: { ask: PermissionRequest, map: { session_id: session_id } }\n", 1)
	return []byte(strings.Replace(doc, "id: mini", "id: "+id, 1))
}

func TestValidateAll_TheShippedDescriptorsAreCleanAndHaveNoSource(t *testing.T) {
	catalog := memoryCatalog{embedded: map[string][]byte{"claude": cleanDescriptor("claude"), "codex": cleanDescriptor("codex")}}

	reports, err := conform.ValidateAll(catalog, svgicon.NewValidator())

	require.NoError(t, err)
	require.Len(t, reports, 2)
	for _, summary := range reports {
		assert.Empty(t, summary.Findings, summary.ID)
		assert.True(t, summary.OK(), summary.ID)
		assert.Empty(t, summary.Source)
		encoded, marshalErr := json.Marshal(summary)
		require.NoError(t, marshalErr)
		assert.Contains(t, string(encoded), `"findings":[]`, summary.ID)
	}
}

func TestValidateAll_AnOverrideShadowsTheShippedDescriptorAndFallsBack(t *testing.T) {
	catalog := memoryCatalog{
		embedded:  map[string][]byte{"codex": cleanDescriptor("codex")},
		overrides: map[string][]byte{"codex": []byte("id: codex\n")},
	}

	reports, err := conform.ValidateAll(catalog, svgicon.NewValidator())

	require.NoError(t, err)
	require.Len(t, reports, 1)
	assert.Equal(t, "overrides/codex.yaml", reports[0].Source)
	assert.False(t, reports[0].OK(), "an override missing its spawn block is blocked")
	assert.True(t, reports[0].FellBack)
}

func TestValidateAll_AnOverrideWithNoShippedDefaultDoesNotFallBack(t *testing.T) {
	catalog := memoryCatalog{overrides: map[string][]byte{"acme": []byte(blockedDescriptor)}}

	reports, err := conform.ValidateAll(catalog, svgicon.NewValidator())

	require.NoError(t, err)
	require.Len(t, reports, 1)
	assert.False(t, reports[0].OK())
	assert.False(t, reports[0].FellBack)
	assert.Equal(t, "acme", reports[0].ID)
}

func TestValidateAll_AReportWithoutAnIDTakesTheSourceID(t *testing.T) {
	catalog := memoryCatalog{overrides: map[string][]byte{"acme": []byte("spawn: [\n")}}

	reports, err := conform.ValidateAll(catalog, svgicon.NewValidator())

	require.NoError(t, err)
	assert.Equal(t, "acme", reports[0].ID)
}

func TestValidateAll_SaysWhichDescriptorsTheUserAdded(t *testing.T) {
	catalog := memoryCatalog{
		embedded:  map[string][]byte{"claude": cleanDescriptor("claude"), "codex": cleanDescriptor("codex")},
		overrides: map[string][]byte{"acme": []byte(blockedDescriptor), "broken": []byte("spawn: [\n"), "codex": cleanDescriptor("codex")},
	}

	reports, err := conform.ValidateAll(catalog, svgicon.NewValidator())

	require.NoError(t, err)
	custom := map[string]bool{}
	for _, summary := range reports {
		custom[summary.ID] = summary.Custom
	}
	assert.Equal(t, map[string]bool{"acme": true, "broken": true, "claude": false, "codex": false}, custom)
	encoded, err := json.Marshal(reports[0])
	require.NoError(t, err)
	assert.Contains(t, string(encoded), `"custom":true`)
}

func TestValidateAll_ACatalogFailureIsReturned(t *testing.T) {
	_, err := conform.ValidateAll(memoryCatalog{listErr: errCatalogDown}, svgicon.NewValidator())

	require.ErrorIs(t, err, errCatalogDown)
}
