package conform_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadFinding_ALoadRuleIsReportedWithItsRuleAndPath(t *testing.T) {
	report := validate([]byte("id: bare\nspawn:\n  cmd: bare\n"))

	finding := findingFor(t, report, "load.spawn_command")

	assert.Equal(t, "spawn", finding.Path)
	assert.Equal(t, 2, finding.Line)
	assert.NotEmpty(t, finding.Hint)
}

func TestLoadFinding_AnEventOutsideTheVocabularyPointsAtTheEvent(t *testing.T) {
	doc := minimal("events:\n  turn_stopped:\n    in: Stop\n    map: { session_id: session_id }\n")

	finding := findingFor(t, validate(doc), "load.parse")

	assert.Equal(t, "events.turn_stopped", finding.Path)
	assert.Equal(t, lineOf(t, doc, "  turn_stopped:"), finding.Line)
	assert.NotEmpty(t, finding.Hint)
}

func TestLoadFinding_ARuleWithoutAHintSaysToSeeTheMessage(t *testing.T) {
	report := validate([]byte(websocketProvider + "    serve: [agent-cli, serve]\n"))

	finding := findingFor(t, report, "load.api_transport")

	assert.Equal(t, "see the message", finding.Hint)
	assert.NotEmpty(t, finding.Message)
}
