package invocation

import (
	"cmp"
	"maps"
	"slices"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgertool "github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
)

type Index struct {
	tools map[string]entry
}

func (i Index) Clone() Index { return Index{tools: maps.Clone(i.tools)} }

func (i *Index) Apply(r ledgerrow.Row) {
	body, err := ledgerrow.DecodeBody[ledgertool.Call](r)
	if err != nil {
		return
	}
	if i.tools == nil {
		i.tools = map[string]entry{}
	}
	key := ledgerrow.ScopedKey(r.Scope, body.ToolID)
	t, seen := i.tools[key]
	if !seen {
		t = entry{turnID: r.TurnID, seq: r.Seq}
	}
	t.name, t.input = cmp.Or(t.name, body.Name), cmp.Or(t.input, body.InputKey)
	t.kind, t.target = cmp.Or(t.kind, body.Kind), cmp.Or(t.target, body.Target)
	t.cwd, t.ref = cmp.Or(t.cwd, body.Cwd), cmp.Or(t.ref, body.Ref)
	if !slices.Contains(t.phases, body.Phase) {
		t.phases = append(slices.Clip(t.phases), body.Phase)
	}
	i.tools[key] = t
}

func (i *Index) Forget(turnID string) {
	maps.DeleteFunc(i.tools, func(
		_ string,
		t entry,
	) bool {
		return t.turnID == turnID
	})
}

func (i Index) Turn(
	scope,
	toolID string,
) (
	string,
	bool,
) {
	t, ok := i.tools[ledgerrow.ScopedKey(scope, toolID)]
	return t.turnID, ok
}

func (i Index) HasPhase(
	scope,
	toolID,
	phase string,
) bool {
	return slices.Contains(i.tools[ledgerrow.ScopedKey(scope, toolID)].phases, phase)
}

func (i Index) Aim(
	scope,
	toolID string,
) (
	kind,
	target string,
) {
	t := i.tools[ledgerrow.ScopedKey(scope, toolID)]
	return t.kind, t.target
}

func (i Index) Run(
	scope,
	toolID string,
) (
	cwd,
	handle string,
) {
	t := i.tools[ledgerrow.ScopedKey(scope, toolID)]
	return t.cwd, t.ref
}

func (i Index) OpenOfRef(
	scope,
	processRef string,
) (
	string,
	bool,
) {
	var found newest
	for key, t := range i.tools {
		toolScope, toolID := ledgerrow.SplitScopedKey(key)
		matches := processRef != "" && t.ref == processRef && !t.closed()
		if toolScope == scope && matches {
			found.offer(t.seq, toolID)
		}
	}
	return found.id, found.id != ""
}

func (i Index) OpenNamed(
	turnID string,
	names []string,
) (ids []string) {
	for key, t := range i.tools {
		scope, toolID := ledgerrow.SplitScopedKey(key)
		running := t.turnID == turnID && slices.Contains(names, t.name) && !t.closed()
		if scope == "" && running {
			ids = append(ids, toolID)
		}
	}
	slices.Sort(ids)
	return ids
}

func (i Index) IsOpen(
	scope,
	toolID string,
) bool {
	t, ok := i.tools[ledgerrow.ScopedKey(scope, toolID)]
	return ok && !t.closed()
}

func (i Index) HasInput(
	scope,
	toolID string,
) bool {
	return i.tools[ledgerrow.ScopedKey(scope, toolID)].input != ""
}

func (i Index) Open(
	scope,
	name,
	inputKey string,
) (
	id string,
	bound,
	anyOpen bool,
) {
	var given, unknown newest
	for key, t := range i.tools {
		toolScope, toolID := ledgerrow.SplitScopedKey(key)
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
