package conform

import (
	"maps"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

const (
	idPlaceholder     = "{id}"
	persistsTurnStart = "turn_start"
	persistsTurnEnd   = "turn_end"
)

func sessionRules(
	doc document,
	descriptor *spec.Descriptor,
) []Finding {
	return slices.Concat(
		sessionArgRules(doc, descriptor.Session),
		unrecognisedRefusalRules(doc, descriptor),
		persistsRules(doc, descriptor.Session),
		refusalRules(doc, descriptor),
	)
}

func sessionArgRules(
	doc document,
	session spec.SessionSpec,
) (findings []Finding) {
	if session.Resume != nil && !strings.Contains(session.Resume.Arg, idPlaceholder) {
		findings = append(findings, doc.errorAt("session.resume_id", "session.resume.arg",
			"session.resume.arg never names the session ({id})",
			`write the resume argv with {id} where the CLI takes the session, e.g. "<flag> {id}"`))
	}
	if session.Assign != nil && !strings.Contains(session.Assign.Arg, idPlaceholder) {
		findings = append(findings, doc.errorAt("session.assign_id", "session.assign.arg",
			"session.assign.arg never names the session ({id})",
			`write the assign argv with {id} where the CLI takes the session, e.g. "<flag> {id}"`))
	}
	return findings
}

func unrecognisedRefusalRules(
	doc document,
	descriptor *spec.Descriptor,
) (findings []Finding) {
	session := descriptor.Session
	if session.Refused != nil {
		return nil
	}
	if session.Resume != nil {
		findings = append(findings, doc.finding(unrecognisedSeverity(descriptor), "session.refusal_unrecognised", "session.resume",
			"a refused resume is never recognised: a chat keeps a session the CLI cannot load",
			"declare session.refused (exit_code, needles) with the line the CLI prints when it cannot resume"))
	}
	if event, found := connectionResume(descriptor); found {
		findings = append(findings, doc.errorAt("session.refusal_unrecognised", "events."+event+".resume",
			"a refused resume is never recognised: a chat keeps a session the server cannot load",
			"declare session.refused (rpc_code, needles) with the error the server answers a resume it refuses"))
	}
	return findings
}

func unrecognisedSeverity(descriptor *spec.Descriptor) Severity {
	if isAPITransport(descriptor) {
		return SeverityError
	}
	return SeverityWarning
}

func isAPITransport(descriptor *spec.Descriptor) bool {
	return descriptor.Runtime.Transport == string(spec.ChannelAPI)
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
	doc document,
	session spec.SessionSpec,
) (findings []Finding) {
	if session.Resume != nil && session.Persists == "" {
		findings = append(findings, doc.errorAt("session.persists_missing", "session.resume",
			"a resumable session never says when the CLI has written it: a chat may resume one that is not there",
			`set session.persists to "turn_start" or "turn_end"`))
	}
	if session.Persists != "" && !knownPersists(session.Persists) {
		findings = append(findings, doc.errorAt("session.persists", "session.persists",
			"session.persists is "+session.Persists,
			`write "turn_start" or "turn_end": when the CLI has written a session it can resume`))
	}
	return findings
}

func knownPersists(value string) bool {
	return value == persistsTurnStart || value == persistsTurnEnd
}

func refusalRules(
	doc document,
	descriptor *spec.Descriptor,
) (findings []Finding) {
	refused := descriptor.Session.Refused
	if refused == nil {
		return nil
	}
	if isAPITransport(descriptor) && refused.RPCCode == 0 {
		findings = append(findings, doc.errorAt("session.refused_rpc", "session.refused",
			"an api provider's refused resume names no rpc_code: a refusal over the connection is never recognised",
			"set session.refused.rpc_code to the JSON-RPC error code the server answers a lost session with"))
	}
	if descriptor.Session.Resume != nil && refused.ExitCode == 0 {
		findings = append(findings, doc.errorAt("session.refused_exit", "session.refused",
			"session.refused.exit_code is 0, the code of a CLI that succeeded",
			"set the code the CLI exits with when it refuses"))
	}
	if len(refused.Needles) == 0 || slices.Contains(refused.Needles, "") {
		findings = append(findings, doc.errorAt("session.refused_needles", "session.refused",
			"session.refused needs non-empty needles",
			"add the text of the line the CLI prints when it refuses a resume"))
	}
	return findings
}
