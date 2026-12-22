package channel_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
)

const websocketProvider = apiProvider + "  api:\n" +
	"    protocol: jsonrpc\n    delivery: websocket\n    format: jsonrpc_text\n    connect: [agent-cli, ws-ticket, --json]\n" +
	"    connect_map: { url: url }\n    handshake: { call: hello }\n"

func TestChannelRules_CurlHookWiringOutsideHooksInjectionIsAnError(t *testing.T) {
	summary := validate(minimal(
		"config_injection:\n  - pass_arg: { arg: -c, value: \"hooks.Stop={hook_curl} {hook_url}/turn_stop\" }\n",
	))

	finding := findingFor(t, summary, "hooks.in_config_injection")

	assert.Equal(t, "config_injection[0]", finding.Path)
}

func TestChannelRules_HookEventsWithNoWiringAreAnError(t *testing.T) {
	summary := validate(minimal("events:\n  session_start:\n    in: SessionStart\n    map: { session_id: session_id }\n"))

	finding := findingFor(t, summary, "hooks.not_wired")

	assert.Equal(t, "hooks_injection", finding.Path)
	assert.Contains(t, finding.Hint, "{hook_url}")
	assert.NotContains(t, finding.Hint, "crowbar_hook")
}

func TestChannelRules_AnAPIProviderNeedsAServeArgv(t *testing.T) {
	summary := validate([]byte(apiProvider + "  api: { protocol: jsonrpc2 }\n"))

	finding := findingFor(t, summary, "runtime.api_serve")

	assert.Equal(t, "runtime.api", finding.Path)
	assert.Equal(t, 7, finding.Line)
}

func TestChannelRules_AnEndpointDeliveryNeedsNoServe(t *testing.T) {
	assert.NotContains(t, rulesOf(validate([]byte(websocketProvider))), "runtime.api_serve")
	assert.NotContains(t, rulesOf(validate([]byte(websocketProvider))), "load.api_transport")

	withServe := validate([]byte(websocketProvider + "    serve: [agent-cli, serve]\n"))

	assert.Contains(t, rulesOf(withServe), "load.api_transport")
}

func TestChannelRules_AnAPIProviderDeclaresItsHandshake(t *testing.T) {
	api := apiProvider + "  api:\n    protocol: jsonrpc2\n    serve: [api, serve]\n"

	finding := findingFor(t, validate([]byte(api)), "runtime.api_handshake")

	assert.Equal(t, "runtime.api", finding.Path)
	assert.Equal(t, report.SeverityError, finding.Severity)
	declared := validate([]byte(api + "    handshake: { call: open, notify: opened }\n"))
	assert.NotContains(t, rulesOf(declared), "runtime.api_handshake")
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

func validate(
	raw []byte,
) report.Summary {
	return conform.Validate(raw, svgicon.NewValidator())
}

func rulesOf(summary report.Summary) (rules []string) {
	rules = make([]string, 0, len(summary.Findings))
	for _, finding := range summary.Findings {
		rules = append(rules, finding.Rule)
	}
	return rules
}

func minimal(extra string) []byte {
	return []byte("id: mini\nspawn:\n  cmd: mini\n  interactive_required: true\nruntime:\n  transport: hooks\n  hooks: { format: json, delivery: http }\n" + extra)
}
