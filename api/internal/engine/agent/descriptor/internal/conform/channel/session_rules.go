package channel

import (
	"maps"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/document"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

const (
	idPlaceholder     = "{id}"
	persistsTurnStart = "turn_start"
	persistsTurnEnd   = "turn_end"
)

func SessionRules(
	doc document.YAML,
	descriptor *spec.Descriptor,
) []report.Finding {
	return slices.Concat(
		sessionArgRules(doc, descriptor.Session),
		unrecognisedRefusalRules(doc, descriptor),
		persistsRules(doc, descriptor.Session),
		refusalRules(doc, descriptor),
	)
}

func sessionArgRules(
	doc document.YAML,
	declared session.Spec,
) (findings []report.Finding) {
	if declared.Resume != nil && !strings.Contains(declared.Resume.Arg, idPlaceholder) {
		findings = append(findings, doc.ErrorAt("session.resume_id", "session.resume.arg",
			"session.resume.arg never names the session ({id})",
			`write the resume argv with {id} where the CLI takes the session, e.g. "<flag> {id}"`))
	}
	if declared.Assign != nil && !strings.Contains(declared.Assign.Arg, idPlaceholder) {
		findings = append(findings, doc.ErrorAt("session.assign_id", "session.assign.arg",
			"session.assign.arg never names the session ({id})",
			`write the assign argv with {id} where the CLI takes the session, e.g. "<flag> {id}"`))
	}
	return findings
}

func unrecognisedRefusalRules(
	doc document.YAML,
	descriptor *spec.Descriptor,
) (findings []report.Finding) {
	declared := descriptor.Session
	if declared.Refused != nil {
		return nil
	}
	if declared.Resume != nil {
		findings = append(findings, doc.Finding(unrecognisedSeverity(descriptor), "session.refusal_unrecognised", "session.resume",
			"a refused resume is never recognised: a chat keeps a session the CLI cannot load",
			"declare session.refused (exit_code, needles) with the line the CLI prints when it cannot resume"))
	}
	if event, found := connectionResume(descriptor); found {
		findings = append(findings, doc.ErrorAt("session.refusal_unrecognised", "events."+event+".resume",
			"a refused resume is never recognised: a chat keeps a session the server cannot load",
			"declare session.refused (rpc_code, needles) with the error the server answers a resume it refuses"))
	}
	return findings
}

func unrecognisedSeverity(descriptor *spec.Descriptor) report.Severity {
	if IsAPITransport(descriptor) {
		return report.SeverityError
	}
	return report.SeverityWarning
}

func IsAPITransport(descriptor *spec.Descriptor) bool {
	return descriptor.Runtime.Transport == string(wire.ChannelAPI)
}

func connectionResume(descriptor *spec.Descriptor) (
	event string,
	found bool,
) {
	for _, name := range slices.Sorted(maps.Keys(descriptor.Events)) {
		if len(descriptor.Events[name].Resume) > 0 {
			return name, true
		}
	}
	return "", false
}

func persistsRules(
	doc document.YAML,
	declared session.Spec,
) (findings []report.Finding) {
	if declared.Resume != nil && declared.Persists == "" {
		findings = append(findings, doc.ErrorAt("session.persists_missing", "session.resume",
			"a resumable session never says when the CLI has written it: a chat may resume one that is not there",
			`set session.persists to "turn_start" or "turn_end"`))
	}
	if declared.Persists != "" && !knownPersists(declared.Persists) {
		findings = append(findings, doc.ErrorAt("session.persists", "session.persists",
			"session.persists is "+declared.Persists,
			`write "turn_start" or "turn_end": when the CLI has written a session it can resume`))
	}
	return findings
}

func knownPersists(value string) bool {
	return value == persistsTurnStart || value == persistsTurnEnd
}

func refusalRules(
	doc document.YAML,
	descriptor *spec.Descriptor,
) (findings []report.Finding) {
	refused := descriptor.Session.Refused
	if refused == nil {
		return nil
	}
	if IsAPITransport(descriptor) && refused.RPCCode == 0 {
		findings = append(findings, doc.ErrorAt("session.refused_rpc", "session.refused",
			"an api provider's refused resume names no rpc_code: a refusal over the connection is never recognised",
			"set session.refused.rpc_code to the JSON-RPC error code the server answers a lost session with"))
	}
	if descriptor.Session.Resume != nil && refused.ExitCode == 0 {
		findings = append(findings, doc.ErrorAt("session.refused_exit", "session.refused",
			"session.refused.exit_code is 0, the code of a CLI that succeeded",
			"set the code the CLI exits with when it refuses"))
	}
	if len(refused.Needles) == 0 || slices.Contains(refused.Needles, "") {
		findings = append(findings, doc.ErrorAt("session.refused_needles", "session.refused",
			"session.refused needs non-empty needles",
			"add the text of the line the CLI prints when it refuses a resume"))
	}
	return findings
}
