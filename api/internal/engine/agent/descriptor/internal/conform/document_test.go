package conform

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

const sampleDocument = "id: x\nsession:\n  locate:\n    root: ~/.x\n    glob:\n      - a/{id}.jsonl\n      - b/{id}.jsonl\n"

func parsedSample(t *testing.T) document {
	t.Helper()
	var root yaml.Node
	require.NoError(t, yaml.Unmarshal([]byte(sampleDocument), &root))
	return document{root: &root}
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
		assert.Equal(t, want, doc.line(path), path)
	}
}

func TestDocument_AMissingPathFallsBackToItsNearestAncestor(t *testing.T) {
	doc := parsedSample(t)

	assert.Equal(t, 3, doc.line("session.locate.root_env"))
	assert.Equal(t, 5, doc.line("session.locate.glob[9]"))
	assert.Zero(t, doc.line("nowhere.at.all"))
}

func TestDocument_PathAtNamesTheKeyOnALine(t *testing.T) {
	doc := parsedSample(t)

	assert.Equal(t, "session.locate.root", doc.pathAt(4))
	assert.Equal(t, "session.locate.glob", doc.pathAt(5))
	assert.Empty(t, doc.pathAt(99))
}

func TestDocument_LookupRefusesAMalformedSegmentAndAScalarIndex(t *testing.T) {
	doc := parsedSample(t)

	assert.Nil(t, doc.lookup("session[x]"))
	assert.Nil(t, doc.lookup("id[0]"))
	assert.NotNil(t, doc.lookup("session.locate.glob[0]"))
}

func TestDocument_AnEmptyDocumentHasNoBody(t *testing.T) {
	assert.Nil(t, document{}.body())
	assert.Zero(t, document{}.line("id"))
}

func TestDocument_FindingsCarryTheLineOfTheirPath(t *testing.T) {
	doc := parsedSample(t)

	finding := doc.errorAt("rule", "session.locate.root", "message", "hint")
	warning := doc.warningAt("rule", "session", "message", "hint")

	assert.Equal(t, Finding{Rule: "rule", Severity: SeverityError, Path: "session.locate.root", Line: 4, Message: "message", Hint: "hint"}, finding)
	assert.Equal(t, SeverityWarning, warning.Severity)
	assert.Equal(t, 2, warning.Line)
}
