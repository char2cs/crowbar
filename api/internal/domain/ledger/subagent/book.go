package subagent

import (
	"cmp"
	"maps"
	"slices"
	"time"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

type Book struct {
	agents  map[string]Agent
	runners map[string]string
}

func spawnKey(toolID string) string { return "\x00" + toolID }

func applier(kind ledgerrow.Kind) (
	func(*Book, ledgerrow.Row),
	bool,
) {
	switch string(kind) {
	case string(ledgerrow.KindTurnStarted):
		return (*Book).startTurn, true
	case string(ledgerrow.KindTurnEnded), string(ledgerrow.KindTurnFailed):
		return (*Book).endTurn, true
	case string(ledgerrow.KindRunnerExited):
		return (*Book).exitRunner, true
	case string(ledgerrow.KindSubagent):
		return (*Book).applyBody, true
	}
	return nil, false
}

func (b *Book) Apply(r ledgerrow.Row) {
	if apply, ok := applier(r.Kind); ok {
		b.init()
		apply(b, r)
	}
}

func (b *Book) init() {
	if b.agents == nil {
		b.agents, b.runners = map[string]Agent{}, map[string]string{}
	}
}

func (b Book) Clone() Book {
	return Book{agents: maps.Clone(b.agents), runners: maps.Clone(b.runners)}
}

func (b Book) All() []Agent {
	out := slices.Collect(maps.Values(b.agents))
	slices.SortFunc(out, func(
		a,
		c Agent,
	) int {
		return cmp.Compare(a.Seq, c.Seq)
	})
	return out
}

func (b Book) Live() []Agent {
	return slices.DeleteFunc(b.All(), func(a Agent) bool { return !a.Status.Live() })
}

func (b Book) Running() bool {
	return slices.ContainsFunc(b.Live(), func(a Agent) bool { return a.Status == Running })
}

func (b Book) Of(scope string) (
	Agent,
	bool,
) {
	a, ok := b.agents[scope]
	return a, ok && scope != ""
}

func (b Book) Spawned(toolID string) (
	Agent,
	bool,
) {
	if a, ok := b.agents[spawnKey(toolID)]; ok {
		return a, true
	}
	for _, a := range b.agents {
		if a.SpawnToolID == toolID && toolID != "" {
			return a, true
		}
	}
	return Agent{}, false
}

func (b Book) TurnOf(scope string) (
	string,
	bool,
) {
	a, ok := b.Of(scope)
	return a.TurnID, ok
}

func (b Book) Open(scope string) bool {
	a, ok := b.Of(scope)
	return ok && a.Status != Done && a.Status != Failed
}

func (b Book) Waits(scope string) bool {
	a, ok := b.Of(scope)
	return ok && a.Status == Running && !a.outlived
}

func (b *Book) startTurn(r ledgerrow.Row) {
	if body, err := ledgerrow.DecodeBody[turn.Started](r); err == nil && r.Scope == "" {
		b.runners[r.TurnID] = body.RunnerID
	}
}

func (b *Book) exitRunner(r ledgerrow.Row) {
	body, err := ledgerrow.DecodeBody[runner.Exited](r)
	if err != nil {
		return
	}
	b.interrupt(r, func(a Agent) bool {
		return a.runnerID == "" || a.runnerID == body.RunnerID
	})
}

func (b *Book) applyBody(r ledgerrow.Row) {
	if body, err := ledgerrow.DecodeBody[Body](r); err == nil {
		b.applyRow(r, body)
	}
}

func (b *Book) applyRow(
	r ledgerrow.Row,
	body Body,
) {
	switch body.Phase {
	case Start:
		b.start(r, body)
	case Bound:
		b.bind(r, body)
	case Resume:
		b.resume(r)
	case Result, Stop:
		b.finish(r, body)
	}
}

func (b *Book) start(
	r ledgerrow.Row,
	body Body,
) {
	if r.Scope == "" {
		if _, seen := b.Spawned(body.SpawnToolID); seen || body.SpawnToolID == "" {
			return
		}
		b.agents[spawnKey(body.SpawnToolID)] = b.newAgent(r, body, Starting)
		return
	}
	if a, seen := b.agents[r.Scope]; seen {
		a.Type, a.Title = cmp.Or(a.Type, body.Type), cmp.Or(a.Title, body.Title)
		b.agents[r.Scope] = a
		return
	}
	b.agents[r.Scope] = b.newAgent(r, body, Running)
	if body.SpawnToolID != "" {
		b.bind(r, body)
	}
}

func (b *Book) newAgent(
	r ledgerrow.Row,
	body Body,
	status Status,
) Agent {
	return Agent{
		Scope: r.Scope, SpawnToolID: body.SpawnToolID, Type: body.Type, Title: body.Title, Status: status,
		TurnID: r.TurnID, StartedAt: r.At, Seq: r.Seq, runnerID: b.runners[r.TurnID],
	}
}

func (b *Book) bind(
	r ledgerrow.Row,
	body Body,
) {
	if r.Scope == "" || body.SpawnToolID == "" {
		return
	}
	starting, hadStart := b.agents[spawnKey(body.SpawnToolID)]
	delete(b.agents, spawnKey(body.SpawnToolID))
	a, announced := b.agents[r.Scope]
	switch {
	case announced:
		a.SpawnToolID = cmp.Or(a.SpawnToolID, body.SpawnToolID)
		a.Title, a.Type = cmp.Or(a.Title, starting.Title), cmp.Or(a.Type, starting.Type)
		if hadStart && starting.Seq < a.Seq {
			a.Seq, a.StartedAt, a.TurnID, a.runnerID = starting.Seq, starting.StartedAt, starting.TurnID, starting.runnerID
		}
	case hadStart:
		a = starting
		a.Scope = r.Scope
		a.Status, _ = a.Status.Next(Running)
	default:
		a = b.newAgent(r, body, Running)
	}
	a.Type = cmp.Or(a.Type, body.Type)
	b.agents[r.Scope] = a
}

func (b *Book) resume(r ledgerrow.Row) {
	a, ok := b.agents[r.Scope]
	if !ok {
		return
	}
	if next, moved := a.Status.Next(Running); moved {
		a.Status, a.EndedAt, a.EndSeq, a.Result, a.outlived = next, time.Time{}, 0, "", false
		b.agents[r.Scope] = a
	}
}

func (b *Book) finish(
	r ledgerrow.Row,
	body Body,
) {
	key := r.Scope
	if key == "" {
		key = spawnKey(body.SpawnToolID)
	}
	a, ok := b.agents[key]
	if !ok {
		return
	}
	to := Done
	if s := Status(body.Status); s == Failed || s == Interrupted {
		to = s
	}
	if next, moved := a.Status.Next(to); moved {
		a.Status, a.EndedAt, a.EndSeq = next, r.At, r.Seq
	}
	a.Result = cmp.Or(a.Result, body.Result)
	if body.Usage != nil && a.Usage == (Usage{}) {
		a.Usage = *body.Usage
	}
	b.put(key, a)
}

func (b *Book) put(
	key string,
	a Agent,
) {
	if a.forgotten && a.settled() {
		delete(b.agents, key)
		return
	}
	b.agents[key] = a
}

func (b *Book) endTurn(r ledgerrow.Row) {
	if r.Scope != "" {
		return
	}
	for key, a := range b.agents {
		switch {
		case a.Status == Starting && a.TurnID == r.TurnID:
			a.Status, a.EndedAt, a.EndSeq = Abandoned, r.At, r.Seq
		case a.Status == Running:
			a.outlived = true
		default:
			continue
		}
		b.put(key, a)
	}
}

func (b *Book) interrupt(
	r ledgerrow.Row,
	which func(Agent) bool,
) {
	for key, a := range b.agents {
		if a.Status.Live() && which(a) {
			a.Status, a.EndedAt, a.EndSeq = Interrupted, r.At, r.Seq
			b.put(key, a)
		}
	}
}

func (b *Book) Forget(turnID string) {
	for key, a := range b.agents {
		if a.TurnID != turnID {
			continue
		}
		a.forgotten = true
		b.put(key, a)
	}
	delete(b.runners, turnID)
}
