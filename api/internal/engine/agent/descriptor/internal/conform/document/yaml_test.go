package document

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
)

const sampleDocument = "id: x\nsession:\n  locate:\n    root: ~/.x\n    glob:\n      - a/{id}.jsonl\n      - b/{id}.jsonl\n"

func parsedSample(t *testing.T) YAML {
	t.Helper()
	var root yaml.Node
	require.NoError(t, yaml.Unmarshal([]byte(sampleDocument), &root))
	return YAML{Root: &root}
}

func TestDocument_LineIsTheKeyOrItemThePathNames(t *testing.T) {
	doc := parsedSample(t)

	cases := map[string]int{
		"id":                     1,
		"session":                2,
		"session.locate.root":    4,
		"session.locate.glob[1]": 7,
	}
	for path, want := range cases {
		assert.Equal(t, want, doc.Line(path), path)
	}
}

func TestDocument_AMissingPathFallsBackToItsNearestAncestor(t *testing.T) {
	doc := parsedSample(t)

	assert.Equal(t, 3, doc.Line("session.locate.root_env"))
	assert.Equal(t, 5, doc.Line("session.locate.glob[9]"))
	assert.Zero(t, doc.Line("nowhere.at.all"))
}

func TestDocument_PathAtNamesTheKeyOnALine(t *testing.T) {
	doc := parsedSample(t)

	assert.Equal(t, "session.locate.root", doc.PathAt(4))
	assert.Equal(t, "session.locate.glob", doc.PathAt(5))
	assert.Empty(t, doc.PathAt(99))
}

func TestDocument_LookupRefusesAMalformedSegmentAndAScalarIndex(t *testing.T) {
	doc := parsedSample(t)

	assert.Nil(t, doc.Lookup("session[x]"))
	assert.Nil(t, doc.Lookup("id[0]"))
	assert.NotNil(t, doc.Lookup("session.locate.glob[0]"))
}

func TestDocument_AnEmptyDocumentHasNoBody(t *testing.T) {
	assert.Nil(t, YAML{}.body())
	assert.Zero(t, YAML{}.Line("id"))
}

func TestDocument_FindingsCarryTheLineOfTheirPath(t *testing.T) {
	doc := parsedSample(t)

	finding := doc.ErrorAt("rule", "session.locate.root", "message", "hint")
	warning := doc.WarningAt("rule", "session", "message", "hint")

	assert.Equal(t, report.Finding{Rule: "rule", Severity: report.SeverityError, Path: "session.locate.root", Line: 4, Message: "message", Hint: "hint"}, finding)
	assert.Equal(t, report.SeverityWarning, warning.Severity)
	assert.Equal(t, 2, warning.Line)
}
