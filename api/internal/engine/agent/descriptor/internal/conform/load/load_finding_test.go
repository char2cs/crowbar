package load_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
)

func TestLoadFinding_ALoadRuleIsReportedWithItsRuleAndPath(t *testing.T) {
	summary := validate([]byte("id: bare\nspawn:\n  cmd: bare\n"))

	finding := findingFor(t, summary, "load.spawn_command")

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
	summary := validate([]byte(websocketProvider + "    serve: [agent-cli, serve]\n"))

	finding := findingFor(t, summary, "load.api_transport")

	assert.Equal(t, "see the message", finding.Hint)
	assert.NotEmpty(t, finding.Message)
}

func lineOf(
	t *testing.T,
	raw []byte,
	prefix string,
) int {
	t.Helper()
	for index, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, prefix) {
			return index + 1
		}
	}
	t.Fatalf("no line starts with %q", prefix)
	return 0
}

func findingFor(
	t *testing.T,
	reportValue report.Summary,
	rule string,
) report.Finding {
	t.Helper()
	index := slices.IndexFunc(reportValue.Findings, func(finding report.Finding) bool { return finding.Rule == rule })
	require.GreaterOrEqual(t, index, 0, "no %s finding in %+v", rule, reportValue.Findings)
	return reportValue.Findings[index]
}

const websocketProvider = apiProvider + "  api:\n" +
	"    protocol: jsonrpc\n    delivery: websocket\n    format: jsonrpc_text\n    connect: [agent-cli, ws-ticket, --json]\n" +
	"    connect_map: { url: url }\n    handshake: { call: hello }\n"

const apiProvider = "id: api\nspawn:\n  cmd: api\n  interactive_required: true\nruntime:\n  transport: api\n"
