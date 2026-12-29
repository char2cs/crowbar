package load

import (
	"cmp"
	"errors"
	"regexp"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/document"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/parse"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
)

const (
	eventNamePattern = `event "([^"]+)"`
	identityRuleName = "identity"
)

func loadRules() map[string]loadRule {
	return map[string]loadRule{
		"parse":                 {"events", "the event table must match Crowbar's vocabulary"},
		identityRuleName:        {"id", "set a non-empty id matching the file name"},
		"spawn_command":         {"spawn", "set spawn.cmd and spawn.interactive_required: true"},
		"mcp_wire":              {"mcp_wire", "set mcp_wire.kind to json_file, config_flags or relay with the fields that kind needs, give max_servers and tool_wait_sec a whole number from 1 up or leave them out for an agent without that limit, or leave mcp_wire out for an agent without Crowbar tools"},
		"prompt_submit":         {"presentation.prompt_submit", "prompt_submit needs strategy restart_tui and a session.resume; type needs input: paste, a submit key, a composer.row_prefix and accepts_during moments among turn and compaction; composer.at_work needs a hint or an activity pattern that starts with ^"},
		"catalog_bounds":        {"presentation.slash_catalog", "keep the slash catalog's limits within Crowbar's bounds"},
		"catalog_command":       {"presentation.slash_catalog", "declare a runnable catalog command"},
		"catalog_item_mapping":  {"presentation.slash_catalog", "map every catalog item field Crowbar reads"},
		"catalog_static":        {"presentation.slash_catalog", "give each builtin a bare command name, and each workspace entry a clean relative dir and a plain file name"},
		"catalog_adapter":       {"presentation.slash_catalog", "name a catalog adapter Crowbar ships"},
		"telemetry":             {"telemetry", "declare a telemetry probe Crowbar can run"},
		"selection_strategy":    {"model", "declare how a model/effort selection reaches the CLI"},
		"selection_apply":       {"model", "each selection strategy needs its apply steps"},
		"selection_api_carrier": {"model", "an api-transport provider needs api_apply for its selection"},
		"context_channel":       {"inject", "send {context} in prompt.fresh, or declare inject: [{at: context, prompt_lead: \"{context}\"}]"},
		"model_catalog":         {"model", "declare the models the picker offers"},
		"model_discover":        {"model.discover", "a discover source needs a command and a parse rule"},
		"model_manifest":        {"model.discover", "a manifest source needs items_path"},
		"effort_catalog":        {"effort", "declare the efforts each model offers"},
		"terminal_prompts":      {"terminal_prompts", "each terminal prompt needs a needle (and a known kind, if any)"},
		"terminal_notices":      {"terminal_notices", "each terminal notice needs a needle and a known kind"},
		"injected_prompts":      {"injected_prompts", "each injected prompt needs a valid match"},
		"surfaces":              {"surfaces", "surfaces must name a channel the runtime declares"},
		"api_transport":         {"runtime.api", "pick delivery stdio, websocket or http and give runtime.api the fields that delivery needs"},
		"event_surfaces":        {"events", "an event's surfaces must be ones the descriptor declares"},
		"rich event mappings":   {"events", "map each event onto Crowbar's own kinds and statuses, with every field its block needs"},
	}
}

func Finding(
	doc document.YAML,
	failure ruleFailure,
) (
	found report.Finding,
) {
	message, event := explained(failure.err)
	found = report.Finding{
		Rule:     "load." + failure.name,
		Severity: report.SeverityError,
		Message:  message,
	}
	if brokenYAML(failure.err, event) {
		return atYAMLLine(found)
	}
	entry := entryOf(failure)
	found.Path, found.Hint = entry.path, entry.hint
	if event != "" {
		found.Path = "events." + event
	}
	found.Line = doc.Line(found.Path)
	return found
}

func explained(
	err error,
) (
	message string,
	event string,
) {
	message = err.Error()
	if match := regexp.MustCompile(eventNamePattern).FindStringSubmatch(message); match != nil {
		event = match[1]
	}
	if errors.Is(err, text.ErrMissingID) {
		return text.ErrMissingID.Error(), event
	}
	var invalid *text.InvalidError
	if !errors.As(err, &invalid) {
		return message, event
	}
	return invalid.Reason, cmp.Or(invalid.Event, event)
}

func entryOf(
	failure ruleFailure,
) loadRule {
	if errors.Is(failure.err, text.ErrMissingID) {
		return loadRules()[identityRuleName]
	}
	return loadRules()[failure.name]
}

func brokenYAML(
	err error,
	event string,
) bool {
	var failed *parse.YAMLError
	if !errors.As(err, &failed) {
		return false
	}
	var mistyped *yaml.TypeError
	return event == "" || errors.As(err, &mistyped)
}

func atYAMLLine(found report.Finding) report.Finding {
	found.Line = document.ErrorLine(found.Message)
	found.Hint = "fix the YAML at that line"
	if found.Line == 0 {
		found.Hint = "fix the YAML"
	}
	return found
}
