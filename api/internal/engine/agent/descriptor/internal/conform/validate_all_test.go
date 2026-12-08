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

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
)

const blockedDescriptor = "id: acme\nspawn:\n  cmd: acme\n"

var errCatalogDown = errors.New("catalog down")

type memoryCatalog struct {
	embedded  map[string][]byte
	overrides map[string][]byte
	listErr   error
}

func (c memoryCatalog) Sources(string) (
	sources []conform.Source,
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
	sources = make([]conform.Source, 0, len(ids))
	for _, id := range slices.Sorted(maps.Keys(ids)) {
		source, _ := c.SourceFor("", id)
		sources = append(sources, source)
	}
	return sources, nil
}

func (c memoryCatalog) SourceFor(
	_ string,
	id string,
) (
	conform.Source,
	bool,
) {
	if raw, ok := c.overrides[id]; ok {
		return conform.Source{ID: id, Path: "overrides/" + id + ".yaml", Raw: raw}, true
	}
	return c.EmbeddedSource(id)
}

func (c memoryCatalog) EmbeddedSource(id string) (
	conform.Source,
	bool,
) {
	raw, ok := c.embedded[id]
	return conform.Source{ID: id, Raw: raw}, ok
}

func cleanDescriptor(id string) []byte {
	doc := strings.Replace(string(complete("")), "events:\n", "events:\n  permission: { ask: PermissionRequest, map: { session_id: session_id } }\n", 1)
	return []byte(strings.Replace(doc, "id: mini", "id: "+id, 1))
}

func TestValidateAll_TheShippedDescriptorsAreCleanAndHaveNoSource(t *testing.T) {
	catalog := memoryCatalog{embedded: map[string][]byte{"claude": cleanDescriptor("claude"), "codex": cleanDescriptor("codex")}}

	reports, err := conform.ValidateAll(catalog, "")

	require.NoError(t, err)
	require.Len(t, reports, 2)
	for _, report := range reports {
		assert.Empty(t, report.Findings, report.ID)
		assert.True(t, report.OK(), report.ID)
		assert.Empty(t, report.Source)
		encoded, marshalErr := json.Marshal(report)
		require.NoError(t, marshalErr)
		assert.Contains(t, string(encoded), `"findings":[]`, report.ID)
	}
}

func TestValidateAll_AnOverrideShadowsTheShippedDescriptorAndFallsBack(t *testing.T) {
	catalog := memoryCatalog{
		embedded:  map[string][]byte{"codex": cleanDescriptor("codex")},
		overrides: map[string][]byte{"codex": []byte("id: codex\n")},
	}

	reports, err := conform.ValidateAll(catalog, "home")

	require.NoError(t, err)
	require.Len(t, reports, 1)
	assert.Equal(t, "overrides/codex.yaml", reports[0].Source)
	assert.False(t, reports[0].OK(), "an override missing its spawn block is blocked")
	assert.True(t, reports[0].FellBack)
}

func TestValidateAll_AnOverrideWithNoShippedDefaultDoesNotFallBack(t *testing.T) {
	catalog := memoryCatalog{overrides: map[string][]byte{"acme": []byte(blockedDescriptor)}}

	reports, err := conform.ValidateAll(catalog, "home")

	require.NoError(t, err)
	require.Len(t, reports, 1)
	assert.False(t, reports[0].OK())
	assert.False(t, reports[0].FellBack)
	assert.Equal(t, "acme", reports[0].ID)
}

func TestValidateAll_AReportWithoutAnIDTakesTheSourceID(t *testing.T) {
	catalog := memoryCatalog{overrides: map[string][]byte{"acme": []byte("spawn: [\n")}}

	reports, err := conform.ValidateAll(catalog, "home")

	require.NoError(t, err)
	assert.Equal(t, "acme", reports[0].ID)
}

func TestValidateAll_ACatalogFailureIsReturned(t *testing.T) {
	_, err := conform.ValidateAll(memoryCatalog{listErr: errCatalogDown}, "home")

	require.ErrorIs(t, err, errCatalogDown)
}

func TestAcceptOverride_OnlyAnErrorFreeDescriptorIsAccepted(t *testing.T) {
	assert.True(t, conform.AcceptOverride(cleanDescriptor("claude")))
	assert.False(t, conform.AcceptOverride([]byte(blockedDescriptor)))
}
