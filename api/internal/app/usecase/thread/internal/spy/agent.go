package spy

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/domain/prompt"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Agent struct {
	Err                error
	Calls              []string
	Record             agent.Thread
	Records            []agent.Thread
	Taken              []string
	Held               agent.ThreadSnapshot
	Runner             string
	Data               []byte
	Summary            string
	Report             agent.Telemetry
	NoTelemetrySurface bool
	Found              bool
	Frames             []agent.Frame
	Page               agent.RowsPage
	RetryOf            string
	Selection          *agent.ChatSelection
	Retracted          agent.RetractResult
	Terminal           string
}

func (f *Agent) record(
	format string,
	args ...any,
) error {
	f.Calls = append(f.Calls, fmt.Sprintf(format, args...))
	return f.Err
}

func (f *Agent) Create(
	_ context.Context,
	req newthread.CreateRequest,
) (
	agent.Thread,
	error,
) {
	return f.Record, f.record("create %s %s", req.ID, req.Space)
}

func (f *Agent) Submit(
	_ context.Context,
	req newthread.CreateRequest,
) error {
	return f.record("submit %s %s", req.ID, req.Space)
}

func (f *Agent) Retry(
	_ context.Context,
	thread domainthread.ID,
) error {
	return f.record("retry %s", thread)
}

func (f *Agent) MoveThread(
	_ context.Context,
	req structure.MoveThreadRequest,
) error {
	return f.record("move %s %s %d", req.ID, req.Parent, req.Index)
}

func (f *Agent) Thread(
	_ context.Context,
	id string,
) (
	[]string,
	error,
) {
	return f.Taken, f.record("delete %s", id)
}

func (f *Agent) Get(
	_ context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	return f.Record, f.record("get %s", id)
}

func (f *Agent) List(
	_ context.Context,
	spaceID string,
) (
	[]agent.Thread,
	error,
) {
	return f.Records, f.record("list %s", spaceID)
}

func (f *Agent) Rename(
	_ context.Context,
	id string,
	title string,
	source string,
) error {
	return f.record("rename %s %s %s", id, title, source)
}

func (f *Agent) SetPermissionLevel(
	_ context.Context,
	id string,
	level string,
) error {
	return f.record("level %s %s", id, level)
}

func (f *Agent) SetSelection(
	_ context.Context,
	id string,
	model string,
	effort string,
) error {
	return f.record("selection %s %s %s", id, model, effort)
}

func (f *Agent) SetSurface(
	_ context.Context,
	id string,
	surface string,
) (
	string,
	error,
) {
	return f.Terminal, f.record("surface %s %s", id, surface)
}

func (f *Agent) CancelMove(
	_ context.Context,
	id string,
	reason string,
) error {
	return f.record("cancel-move %s %s", id, reason)
}

func (f *Agent) Send(
	ctx context.Context,
	threadID string,
	text string,
	requestID string,
	provider string,
	selection *agent.ChatSelection,
) (
	agent.PromptSubmission,
	error,
) {
	f.RetryOf = prompt.RetryOf(ctx)
	f.Selection = selection
	return agent.PromptSubmission{RunnerID: f.Runner, TerminalSessionID: f.Terminal}, f.record("send %s %s %s %s", threadID, text, requestID, provider)
}

func (f *Agent) Retract(
	_ context.Context,
	threadID string,
	requestID string,
) (
	agent.RetractResult,
	error,
) {
	return f.Retracted, f.record("retract %s %s", threadID, requestID)
}

func (f *Agent) Answer(
	_ context.Context,
	threadID string,
	choiceID string,
	optionIDs []string,
	reason string,
	content []byte,
) error {
	return f.record("answer %s %s %v %s %d", threadID, choiceID, optionIDs, reason, len(content))
}

func (f *Agent) AnswerTerminalWait(
	_ context.Context,
	threadID string,
	answerID string,
) error {
	return f.record("terminal-wait %s %s", threadID, answerID)
}

func (f *Agent) Stop(
	_ context.Context,
	threadID string,
) error {
	return f.record("stop %s", threadID)
}

func (f *Agent) Kill(
	_ context.Context,
	threadID string,
) error {
	return f.record("kill %s", threadID)
}

func (f *Agent) StopShell(
	_ context.Context,
	threadID string,
	shellID string,
) error {
	return f.record("stop-shell %s %s", threadID, shellID)
}

func (f *Agent) Resume(
	_ context.Context,
	threadID string,
) (
	string,
	error,
) {
	return f.Runner, f.record("resume %s", threadID)
}

func (f *Agent) Switch(
	_ context.Context,
	threadID string,
	providerID string,
	surface string,
) (
	string,
	error,
) {
	return f.Runner, f.record("switch %s %s %s", threadID, providerID, surface)
}

func (f *Agent) Compact(
	_ context.Context,
	threadID string,
) error {
	return f.record("compact %s", threadID)
}

func (f *Agent) Snapshot(
	_ context.Context,
	threadID string,
) (
	agent.ThreadSnapshot,
	error,
) {
	return f.Held, f.record("snapshot %s", threadID)
}

func (f *Agent) Subscribe(
	_ context.Context,
	threadID string,
	since int64,
	windowBytes int64,
) (
	frames <-chan agent.Frame,
	err error,
) {
	closed := make(chan agent.Frame, len(f.Frames))
	for _, frame := range f.Frames {
		closed <- frame
	}
	close(closed)
	return closed, f.record("subscribe %s %d %d", threadID, since, windowBytes)
}

func (f *Agent) Rows(
	_ context.Context,
	threadID string,
	before int64,
	bytes int64,
) (
	agent.RowsPage,
	error,
) {
	return f.Page, f.record("rows %s %d %d", threadID, before, bytes)
}

func (f *Agent) Row(
	_ context.Context,
	threadID string,
	seq int64,
) (
	ledger.Row,
	error,
) {
	return ledger.Row{}, f.record("row %s %d", threadID, seq)
}

func (f *Agent) TelemetryOnSurface(
	_ context.Context,
	_ string,
) bool {
	return !f.NoTelemetrySurface
}

func (f *Agent) Telemetry(
	threadID string,
) (
	agent.Telemetry,
	bool,
) {
	_ = f.record("telemetry %s", threadID)
	return f.Report, f.Found
}

func (f *Agent) Handoff(
	_ context.Context,
	threadID string,
) (
	string,
	error,
) {
	return f.Summary, f.record("handoff %s", threadID)
}

func (f *Agent) Blob(
	_ context.Context,
	threadID string,
	ref string,
) (
	[]byte,
	error,
) {
	return f.Data, f.record("blob %s %s", threadID, ref)
}
