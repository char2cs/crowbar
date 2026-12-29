package load_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/load"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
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
	assert.Equal(t, "the event table must match Crowbar's vocabulary", finding.Hint)
}

func TestLoadFinding_AMissingIDPointsAtTheID(t *testing.T) {
	finding := findingFor(t, validate([]byte("spawn:\n  cmd: mini\n")), "load.parse")

	assert.Equal(t, "id", finding.Path)
	assert.Equal(t, "missing id", finding.Message)
	assert.Equal(t, "set a non-empty id matching the file name", finding.Hint)
}

func TestLoadFinding_AYAMLFailureSendsTheAuthorToTheYAML(t *testing.T) {
	for _, tc := range []struct {
		name  string
		extra string
		at    string
		hint  string
	}{
		{"a field of the wrong type", "display_name: [a]\n", "display_name:", "fix the YAML at that line"},
		{"a wrong type inside an event", "events:\n  turn_stop:\n    in: Stop\n    surfaces: 5\n", "    surfaces:", "fix the YAML at that line"},
		{"a failure without a line", "events: nope\n", "", "fix the YAML"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := minimal(tc.extra)

			finding := findingFor(t, validate(doc), "load.parse")

			assert.Empty(t, finding.Path)
			assert.Equal(t, tc.hint, finding.Hint)
			assert.Equal(t, namedLine(t, doc, tc.at), finding.Line)
		})
	}
}

func TestLoadFinding_ARichMappingPointsAtItsEvent(t *testing.T) {
	doc := minimal("events:\n  session_start:\n    in: SessionStart\n    map: { session_id: session_id }\n" +
		"  turn_stop:\n    in: Stop\n    map: { message: last }\n    kind_map: { sh: teleport }\n")

	finding := findingFor(t, validate(doc), "load.rich event mappings")

	assert.Equal(t, "events.turn_stop", finding.Path)
	assert.Equal(t, lineOf(t, doc, "  turn_stop:"), finding.Line)
}

func TestLoadFinding_EveryRuleHasAPathAndAHint(t *testing.T) {
	entries := load.RuleEntries()

	for _, candidate := range rule.All() {
		entry, known := entries[candidate.Name()]

		require.True(t, known, "rule %q has no load entry", candidate.Name())
		assert.NotEmpty(t, entry[0], "rule %q has no path", candidate.Name())
		assert.NotEmpty(t, entry[1], "rule %q has no hint", candidate.Name())
	}
}

func TestLoadFinding_AMessageLeavesOutTheDescriptorItBelongsTo(t *testing.T) {
	doc := minimal("mcp_wire:\n  kind: tarball\n")

	finding := findingFor(t, validate(doc), "load.mcp_wire")

	assert.Equal(t, `mcp_wire.kind "tarball" is not json_file, config_flags or relay`, finding.Message)
	assert.Equal(t, "mcp_wire", finding.Path)
	assert.Equal(t, lineOf(t, doc, "mcp_wire:"), finding.Line)
	assert.Contains(t, finding.Hint, "set mcp_wire.kind")
}

func TestLoadFinding_ALimitOfNothingIsRefusedWithItsHint(t *testing.T) {
	doc := minimal("mcp_wire:\n  kind: relay\n  max_servers: 0\n")

	finding := findingFor(t, validate(doc), "load.mcp_wire")

	assert.Equal(t, "mcp_wire.max_servers must be between 1 and 1000", finding.Message)
	assert.Equal(t, "mcp_wire", finding.Path)
	assert.Contains(t, finding.Hint, "max_servers and tool_wait_sec")
}

func namedLine(
	t *testing.T,
	raw []byte,
	prefix string,
) int {
	t.Helper()
	if prefix == "" {
		return 0
	}
	return lineOf(t, raw, prefix)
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
	name string,
) report.Finding {
	t.Helper()
	index := slices.IndexFunc(reportValue.Findings, func(finding report.Finding) bool { return finding.Rule == name })
	require.GreaterOrEqual(t, index, 0, "no %s finding in %+v", name, reportValue.Findings)
	return reportValue.Findings[index]
}
