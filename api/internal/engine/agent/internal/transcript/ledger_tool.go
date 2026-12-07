package transcript

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
)

const (
	ToolPre  = "pre"
	ToolPost = "post"
	ToolFail = "fail"
)

const (
	ToolKindMCP      = "mcp"
	ToolKindSubagent = "subagent"
	ToolKindRead     = "read"
	ToolKindEdit     = "edit"
	ToolKindExecute  = "execute"
	ToolKindMeta     = "meta"
)

func InputKey(input []byte) string {
	dec := json.NewDecoder(bytes.NewReader(input))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil || dec.More() {
		return ""
	}
	canonical, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:])
}

func (s State) ToolTurn(
	scope,
	toolID string,
) (
	string,
	bool,
) {
	t, ok := s.keys.tools[ref(scope, toolID)]
	return t.turnID, ok
}

func (s State) HasToolPhase(
	scope,
	toolID,
	phase string,
) bool {
	return slices.Contains(s.keys.tools[ref(scope, toolID)].phases, phase)
}

func (s State) ToolAim(
	scope,
	toolID string,
) (
	kind,
	target string,
) {
	t := s.keys.tools[ref(scope, toolID)]
	return t.kind, t.target
}

func (s State) ToolRun(
	scope,
	toolID string,
) (
	cwd,
	handle string,
) {
	t := s.keys.tools[ref(scope, toolID)]
	return t.cwd, t.ref
}

func (s State) OpenToolOfRef(
	scope,
	processRef string,
) (
	string,
	bool,
) {
	var found newest
	for key, t := range s.keys.tools {
		toolScope, toolID := unref(key)
		matches := processRef != "" && t.ref == processRef && !t.closed()
		if toolScope == scope && matches {
			found.offer(t.seq, toolID)
		}
	}
	return found.id, found.id != ""
}

func (s State) ToolOpen(
	scope,
	toolID string,
) bool {
	t, ok := s.keys.tools[ref(scope, toolID)]
	return ok && !t.closed()
}

func (s State) HasToolInput(
	scope,
	toolID string,
) bool {
	return s.keys.tools[ref(scope, toolID)].input != ""
}

func (s State) OpenTool(
	scope,
	name,
	inputKey string,
) (
	id string,
	bound,
	anyOpen bool,
) {
	var given, unknown newest
	for key, t := range s.keys.tools {
		toolScope, toolID := unref(key)
		inScope := toolScope == scope && t.name == name
		if !inScope || t.closed() {
			continue
		}
		anyOpen = true
		switch {
		case inputKey == "" || t.input == "":
			unknown.offer(t.seq, toolID)
		case t.input == inputKey:
			given.offer(t.seq, toolID)
		}
	}
	id = cmp.Or(given.id, unknown.id)
	return id, id != "", anyOpen
}

func (s *State) applyToolCall(r Row) {
	body, err := DecodeBody[ToolCall](r)
	if err != nil {
		return
	}
	k := s.keys.init()
	key := ref(r.Scope, body.ToolID)
	t, seen := k.tools[key]
	if !seen {
		t = toolKeys{turnID: r.TurnID, seq: r.Seq}
	}
	t.name, t.input = cmp.Or(t.name, body.Name), cmp.Or(t.input, body.InputKey)
	t.kind, t.target = cmp.Or(t.kind, body.Kind), cmp.Or(t.target, body.Target)
	t.cwd, t.ref = cmp.Or(t.cwd, body.Cwd), cmp.Or(t.ref, body.Ref)
	if !slices.Contains(t.phases, body.Phase) {
		t.phases = append(slices.Clip(t.phases), body.Phase)
	}
	k.tools[key] = t
}

func (n *newest) offer(
	seq int64,
	id string,
) {
	if n.id == "" || seq > n.seq {
		n.seq, n.id = seq, id
	}
}

func (t toolKeys) closed() bool {
	return slices.Contains(t.phases, ToolPost) || slices.Contains(t.phases, ToolFail)
}
