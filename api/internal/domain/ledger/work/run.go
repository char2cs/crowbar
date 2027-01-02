package work

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
)

type Run struct {
	turnID   string
	open     bool
	shown    map[string]struct{}
	alone    map[string]struct{}
	steps    map[string]time.Time
	thoughts map[string]time.Time
}

func RunBefore(
	page []row.Row,
) (
	run *Run,
) {
	run = &Run{
		shown:    map[string]struct{}{},
		alone:    map[string]struct{}{},
		steps:    map[string]time.Time{},
		thoughts: map[string]time.Time{},
	}
	for _, r := range page {
		run.show(r)
	}
	for _, r := range page {
		if run.startsWith(r) {
			break
		}
	}
	return run
}

func (run *Run) Open() bool { return run.open }

func (run *Run) Earlier() (
	earlier *Earlier,
) {
	if len(run.steps) == 0 {
		return nil
	}
	earlier = &Earlier{Steps: int64(len(run.steps))}
	for _, at := range run.steps {
		if earlier.Since.IsZero() || at.Before(earlier.Since) {
			earlier.Since = at
		}
	}
	return earlier
}

func (run *Run) Follow(
	r row.Row,
) {
	foreign := r.Scope != "" || r.TurnID != run.turnID
	if !run.open || foreign {
		return
	}
	if follow, ok := followers()[r.Kind]; ok {
		follow(run, r)
	}
}

func followers() map[row.Kind]func(*Run, row.Row) {
	return map[row.Kind]func(*Run, row.Row){
		row.KindToolCall:      (*Run).followCall,
		row.KindAsk:           (*Run).followCall,
		row.KindReasoning:     (*Run).followThought,
		row.KindTurnStarted:   (*Run).reachStart,
		row.KindAssistantText: (*Run).end,
		row.KindUserMessage:   (*Run).end,
		row.KindMarker:        (*Run).end,
	}
}

func (run *Run) show(
	r row.Row,
) {
	called, ok := callOf(r)
	if !ok {
		return
	}
	run.shown[called.ToolID] = struct{}{}
	run.setApart(r, called)
}

func (run *Run) setApart(
	r row.Row,
	called call,
) {
	if r.Kind == row.KindAsk || called.standsAlone() {
		run.alone[called.ToolID] = struct{}{}
	}
}

func (run *Run) startsWith(
	r row.Row,
) (
	placed bool,
) {
	if r.Scope != "" || r.Kind == row.KindReasoning {
		return false
	}
	called, ok := callOf(r)
	if !ok {
		return r.Kind == row.KindAssistantText || r.Kind == row.KindUserMessage
	}
	_, alone := run.alone[called.ToolID]
	if called.hidden() && !alone {
		return false
	}
	run.turnID, run.open = r.TurnID, !alone
	return true
}

func (run *Run) followCall(
	r row.Row,
) {
	called, ok := callOf(r)
	if !ok {
		return
	}
	run.setApart(r, called)
	if _, alone := run.alone[called.ToolID]; alone {
		delete(run.steps, called.ToolID)
		run.open = called.ToolID != "" && called.Phase != tool.Pre
		return
	}
	if called.hidden() {
		delete(run.steps, called.ToolID)
		run.shown[called.ToolID] = struct{}{}
		return
	}
	if _, shown := run.shown[called.ToolID]; !shown {
		run.steps[called.ToolID] = r.At
	}
}

func (run *Run) followThought(
	r row.Row,
) {
	thought, err := row.DecodeBody[message.Reasoning](r)
	if err == nil {
		run.thoughts[thought.MessageID] = r.At
	}
}

func (run *Run) reachStart(_ row.Row) {
	for id, at := range run.thoughts {
		run.steps["thought "+id] = at
	}
	run.open = false
}

func (run *Run) end(_ row.Row) { run.open = false }
