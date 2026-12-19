package fixture

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

type Runs struct {
	Sends     []usecase.SendRequest
	Retracted [2]string
	Answered  usecase.AnswerRequest
	Waited    [2]string
	Switched  usecase.SwitchRequest
	Resumed   string
	Compacted string
	Stopped   string
	Killed    string
	Shell     [2]string
	Err       error
}

func (f *Runs) Send(
	_ context.Context,
	req usecase.SendRequest,
) (
	submission model.ThreadPromptSubmissionView,
	err error,
) {
	f.Sends = append(f.Sends, req)
	return model.ThreadPromptSubmissionView{RunnerID: "runner-1", TerminalSessionID: "term-1"}, f.Err
}

func (f *Runs) Retract(
	_ context.Context,
	id string,
	requestID string,
) (
	result model.ThreadRetractView,
	err error,
) {
	f.Retracted = [2]string{id, requestID}
	return model.ThreadRetractView{State: "retracted", Text: "draft"}, f.Err
}

func (f *Runs) Answer(
	_ context.Context,
	req usecase.AnswerRequest,
) error {
	f.Answered = req
	return f.Err
}

func (f *Runs) AnswerTerminalWait(
	_ context.Context,
	id string,
	answerID string,
) error {
	f.Waited = [2]string{id, answerID}
	return f.Err
}

func (f *Runs) Resume(
	_ context.Context,
	id string,
) (
	runnerID string,
	err error,
) {
	f.Resumed = id
	return "runner-2", f.Err
}

func (f *Runs) Switch(
	_ context.Context,
	req usecase.SwitchRequest,
) (
	runnerID string,
	err error,
) {
	f.Switched = req
	return "runner-3", f.Err
}

func (f *Runs) Compact(
	_ context.Context,
	id string,
) error {
	f.Compacted = id
	return f.Err
}

func (f *Runs) Stop(
	_ context.Context,
	id string,
) error {
	f.Stopped = id
	return f.Err
}

func (f *Runs) Kill(
	_ context.Context,
	id string,
) error {
	f.Killed = id
	return f.Err
}

func (f *Runs) StopShell(
	_ context.Context,
	id string,
	shellID string,
) error {
	f.Shell = [2]string{id, shellID}
	return f.Err
}
