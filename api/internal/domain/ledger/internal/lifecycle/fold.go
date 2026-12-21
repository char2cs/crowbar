package lifecycle

import (
	"maps"
	"slices"

	"github.com/google/uuid"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

const keepTurns = 2

type Fold struct {
	current  state
	has      bool
	effort   string
	kept     []kept
	provider map[string]string
}

func (f Fold) Clone() Fold {
	f.kept = slices.Clone(f.kept)
	f.provider = maps.Clone(f.provider)
	return f
}

func (f Fold) Running() (
	ledgerturn.Turn,
	bool,
) {
	if f.has && f.current.Status == ledgerturn.StatusRunning {
		return f.current.Turn, true
	}
	return ledgerturn.Turn{}, false
}

func (f Fold) Last() (
	ledgerturn.Turn,
	bool,
) {
	return f.current.Turn, f.has
}

func (f Fold) Effort() string { return f.effort }

func (f Fold) Starts(r ledgerrow.Row) bool {
	return r.Scope != "" || !f.has || (f.current.Status != ledgerturn.StatusRunning && f.current.ID != r.TurnID)
}

func (f Fold) Moved(r ledgerrow.Row) bool {
	return f.has && r.Scope == "" && r.TurnID == f.current.ID &&
		(r.Seq == f.current.startSeq || r.Seq == f.current.closeSeq)
}

func (f *Fold) Start(
	r ledgerrow.Row,
	body ledgerturn.Started,
) (gone string) {
	f.current = state{
		Turn: ledgerturn.Turn{
			ID: r.TurnID, ProviderTurnID: body.ProviderTurnID, RunnerID: body.RunnerID,
			RequestID: body.RequestID, Status: ledgerturn.StatusRunning, StartedAt: r.At,
		},
		provider: body.Provider, sessionID: body.SessionID, persists: body.Persists, startSeq: r.Seq,
	}
	f.has = true
	return f.open(r.TurnID, body.ProviderTurnID, body.RunnerID)
}

func (f *Fold) End(r ledgerrow.Row) bool {
	body, err := ledgerrow.DecodeBody[ledgerturn.Ended](r)
	if err != nil || r.Scope != "" {
		return false
	}
	if !f.has || f.current.ID != r.TurnID {
		return false
	}
	to := ledgerturn.Status(body.Status)
	next, ok := f.current.Status.Next(to)
	if !ok || to == ledgerturn.StatusFailed {
		return false
	}
	f.current.Status, f.current.closeSeq = next, r.Seq
	if body.ProviderTurnID != "" {
		f.provider[body.ProviderTurnID] = r.TurnID
	}
	if body.Effort != "" {
		f.effort = body.Effort
	}
	return true
}

func (f *Fold) Fail(r ledgerrow.Row) bool {
	if _, err := ledgerrow.DecodeBody[ledgerturn.Failed](r); err != nil {
		return false
	}
	if r.Scope != "" || !f.ownsTurn(r.TurnID) {
		return false
	}
	next, ok := f.current.Status.Next(ledgerturn.StatusFailed)
	if ok {
		f.current.Status, f.current.closeSeq = next, r.Seq
	}
	return ok
}

func (f Fold) Session() (
	provider,
	sessionID string,
	closesIt bool,
) {
	done := f.current.Status == ledgerturn.StatusDone
	return f.current.provider, f.current.sessionID, done && f.current.persists == ledgerturn.PersistsEnd
}

func (f *Fold) open(
	turnID,
	providerTurnID,
	runnerID string,
) string {
	if f.provider == nil {
		f.provider = map[string]string{}
	}
	if providerTurnID != "" {
		f.provider[providerTurnID] = turnID
	}
	f.kept = append(slices.Clip(f.kept), kept{id: turnID, runnerID: runnerID})
	if len(f.kept) <= keepTurns {
		return ""
	}
	gone := f.kept[0].id
	f.kept = f.kept[1:]
	maps.DeleteFunc(f.provider, func(
		_,
		t string,
	) bool {
		return t == gone
	})
	return gone
}

func (f Fold) RanOn(
	turnID,
	runnerID string,
) bool {
	ran := f.runnerOf(turnID)
	return ran == "" || ran == runnerID
}

func (f Fold) runnerOf(turnID string) string {
	for _, t := range f.kept {
		if t.id == turnID {
			return t.runnerID
		}
	}
	return ""
}

func (f Fold) Provider(providerTurnID string) (
	string,
	bool,
) {
	id, ok := f.provider[providerTurnID]
	return id, ok && providerTurnID != ""
}

func (f Fold) Runner(runnerID string) (
	string,
	bool,
) {
	for i := len(f.kept) - 1; i >= 0; i-- {
		if t := f.kept[i]; t.runnerID == runnerID && runnerID != "" {
			return t.id, true
		}
	}
	return "", false
}

func (f Fold) Before(turnID string) (
	string,
	bool,
) {
	i := slices.IndexFunc(f.kept, func(t kept) bool { return t.id == turnID })
	if i < 1 || f.kept[i-1].runnerID != f.kept[i].runnerID {
		return "", false
	}
	return f.kept[i-1].id, true
}

func (f Fold) Of(
	runnerID,
	providerTurnID string,
) (
	id string,
	running,
	closed bool,
) {
	ownsTurn := f.has && f.current.RunnerID == runnerID
	if ownsTurn && f.current.Names(providerTurnID) {
		running = f.current.Status == ledgerturn.StatusRunning
		return f.current.ID, running, !running
	}
	id, ok := f.Provider(providerTurnID)
	if providerTurnID == "" {
		id, ok = f.Runner(runnerID)
	}
	notRunning := id != f.current.ID || f.current.Status != ledgerturn.StatusRunning
	if ok && notRunning {
		return id, false, true
	}
	return uuid.NewString(), false, false
}

func (f *Fold) ownsTurn(id string) bool { return f.has && f.current.ID == id }

type kept struct{ id, runnerID string }

type state struct {
	ledgerturn.Turn
	provider, sessionID, persists string
	startSeq, closeSeq            int64
}
