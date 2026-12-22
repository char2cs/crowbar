package parse

import (
	"maps"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/api"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func eventFieldPresence(d *spec.Descriptor) (out map[string]map[string][]string) {
	captured := capturedNames(d)
	out = make(map[string]map[string][]string, len(d.Events))
	for name, e := range d.Events {
		out[name] = presenceOf(e, captured)
	}
	return out
}

func presenceOf(
	e event.Spec,
	captured map[string]struct{},
) map[string][]string {
	switch {
	case !e.Out.Empty():
		return wrapPresence(uncapturedRefs(e.Send, captured))
	case hasSteps(e):
		return wrapPresence(canonicalRefsFromSteps(e.Fresh, e.Resume, e.Action))
	case e.HasChannelBlocks():
		return mergedChannelFields(e)
	default:
		return presence(e.Map)
	}
}

func uncapturedRefs(
	send map[string]any,
	captured map[string]struct{},
) (refs map[string]string) {
	refs = map[string]string{}
	collectCanonicalRefs(send, refs)
	for ref := range refs {
		if _, isCaptured := captured[ref]; isCaptured {
			delete(refs, ref)
		}
	}
	return refs
}

func mergedChannelFields(e event.Spec) (out map[string][]string) {
	out = map[string][]string{}
	if e.API != nil {
		maps.Copy(out, presence(e.API.Map))
	}
	if e.Hooks != nil {
		maps.Copy(out, presence(e.Hooks.Map))
	}
	return out
}

func presence(fields wire.FieldMap) (out map[string][]string) {
	out = make(map[string][]string, len(fields))
	for k, v := range fields {
		out[k] = make([]string, len(v))
	}
	return out
}

func wrapPresence(refs map[string]string) (out map[string][]string) {
	out = make(map[string][]string, len(refs))
	for k, v := range refs {
		out[k] = []string{v}
	}
	return out
}

func capturedNames(d *spec.Descriptor) (out map[string]struct{}) {
	out = map[string]struct{}{}
	for _, remembered := range d.Runtime.API.Remember {
		for name := range remembered.Capture {
			out[api.CapturedNamespace+"."+name] = struct{}{}
		}
	}
	for _, e := range d.Events {
		for _, name := range stepCaptures(e) {
			out[name] = struct{}{}
		}
	}
	return out
}

func stepCaptures(e event.Spec) (names []string) {
	for _, step := range slices.Concat(e.Fresh, e.Resume, e.Action) {
		for name := range step.Capture {
			names = append(names, name)
		}
	}
	return names
}

func canonicalRefsFromSteps(stepLists ...[]payload.CallStep) (out map[string]string) {
	out = map[string]string{}
	for _, steps := range stepLists {
		for _, step := range steps {
			collectCanonicalRefs(step.Send, out)
		}
	}
	return out
}

func collectCanonicalRefs(
	node any,
	out map[string]string,
) {
	switch v := node.(type) {
	case string:
		collectStringRefs(v, out)
	case map[string]any:
		for _, val := range v {
			collectCanonicalRefs(val, out)
		}
	case []any:
		for _, val := range v {
			collectCanonicalRefs(val, out)
		}
	}
}

func collectStringRefs(
	text string,
	out map[string]string,
) {
	rest := text
	for {
		name, after, found := nextRef(rest)
		if !found {
			return
		}
		if name != "" {
			out[name] = text
		}
		rest = after
	}
}

func nextRef(text string) (
	name string,
	after string,
	found bool,
) {
	_, inside, hasOpen := strings.Cut(text, "{")
	if !hasOpen {
		return "", "", false
	}
	return strings.Cut(inside, "}")
}

func hasSteps(e event.Spec) bool {
	return len(e.Fresh) > 0 || len(e.Resume) > 0 || len(e.Action) > 0
}
