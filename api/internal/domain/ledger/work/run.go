package work

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
)

type step struct {
	seq int64
	at  time.Time
}

type Run struct {
	turnID   string
	open     bool
	border   int64
	shown    map[string]struct{}
	alone    map[string]struct{}
	steps    map[string]step
	thoughts map[string]step
}

func RunBefore(
	page []row.Row,
) (
	run *Run,
) {
	run = &Run{
		shown:    map[string]struct{}{},
		alone:    map[string]struct{}{},
		steps:    map[string]step{},
		thoughts: map[string]step{},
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
	counted := Earlier{}
	for _, one := range run.steps {
		if one.seq < run.border {
			continue
		}
		counted.Steps++
		if counted.Since.IsZero() || one.at.Before(counted.Since) {
			counted.Since = one.at
		}
	}
	if counted.Steps == 0 {
		return nil
	}
	return &counted
}

func (run *Run) Follow(
	r row.Row,
) {
	if !run.open || r.Scope != "" {
		return
	}
	if r.TurnID != run.turnID {
		run.meet(r)
		return
	}
	if follow, ok := followers()[r.Kind]; ok {
		follow(run, r)
	}
}

func (run *Run) meet(
	r row.Row,
) {
	if run.border == 0 && parts(r) {
		run.border = r.Seq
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
		return r.Kind == row.KindAssistantText || r.Kind == row.KindTurnStarted || parts(r)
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
		run.steps[called.ToolID] = step{r.Seq, r.At}
	}
}

func (run *Run) followThought(
	r row.Row,
) {
	thought, err := row.DecodeBody[message.Reasoning](r)
	if err == nil {
		run.thoughts[thought.MessageID] = step{r.Seq, r.At}
	}
}

func (run *Run) reachStart(_ row.Row) {
	run.open = false
	if run.workedBeforeBorder() {
		return
	}
	for id, thought := range run.thoughts {
		thought.seq = max(thought.seq, run.border)
		run.steps["thought "+id] = thought
	}
}

func (run *Run) workedBeforeBorder() bool {
	for _, one := range run.steps {
		if one.seq < run.border {
			return true
		}
	}
	return false
}

func (run *Run) end(_ row.Row) { run.open = false }
