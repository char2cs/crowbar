package conform_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
)

const websocketProvider = apiProvider + "  api:\n" +
	"    protocol: jsonrpc\n    delivery: websocket\n    format: jsonrpc_text\n    connect: [agent-cli, ws-ticket, --json]\n" +
	"    connect_map: { url: url }\n    handshake: { call: hello }\n"

func TestChannelRules_CurlHookWiringOutsideHooksInjectionIsAnError(t *testing.T) {
	report := conform.Validate(minimal(
		"config_injection:\n  - pass_arg: { arg: -c, value: \"hooks.Stop={hook_curl} {hook_url}/turn_stop\" }\n",
	))

	finding := findingFor(t, report, "hooks.in_config_injection")

	assert.Equal(t, "config_injection[0]", finding.Path)
}

func TestChannelRules_HookEventsWithNoWiringAreAnError(t *testing.T) {
	report := conform.Validate(minimal("events:\n  session_start:\n    in: SessionStart\n    map: { session_id: session_id }\n"))

	finding := findingFor(t, report, "hooks.not_wired")

	assert.Equal(t, "hooks_injection", finding.Path)
	assert.Contains(t, finding.Hint, "{hook_url}")
	assert.NotContains(t, finding.Hint, "crowbar_hook")
}

func TestChannelRules_AnAPIProviderNeedsAServeArgv(t *testing.T) {
	report := conform.Validate([]byte(apiProvider + "  api: { protocol: jsonrpc2 }\n"))

	finding := findingFor(t, report, "runtime.api_serve")

	assert.Equal(t, "runtime.api", finding.Path)
	assert.Equal(t, 7, finding.Line)
}

func TestChannelRules_AnEndpointDeliveryNeedsNoServe(t *testing.T) {
	assert.NotContains(t, rulesOf(conform.Validate([]byte(websocketProvider))), "runtime.api_serve")
	assert.NotContains(t, rulesOf(conform.Validate([]byte(websocketProvider))), "load.api_transport")

	withServe := conform.Validate([]byte(websocketProvider + "    serve: [agent-cli, serve]\n"))

	assert.Contains(t, rulesOf(withServe), "load.api_transport")
}

func TestChannelRules_AnAPIProviderDeclaresItsHandshake(t *testing.T) {
	api := apiProvider + "  api:\n    protocol: jsonrpc2\n    serve: [api, serve]\n"

	finding := findingFor(t, conform.Validate([]byte(api)), "runtime.api_handshake")

	assert.Equal(t, "runtime.api", finding.Path)
	assert.Equal(t, conform.SeverityError, finding.Severity)
	declared := conform.Validate([]byte(api + "    handshake: { call: open, notify: opened }\n"))
	assert.NotContains(t, rulesOf(declared), "runtime.api_handshake")
}
