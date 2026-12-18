package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/disrupt"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/inquiry"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/utter"
)

const (
	defaultSleepMS    = 1000
	defaultSlowExitMS = 4000
	holdNotice        = "[holding: this turn runs until it is stopped]"
)

func (t *turn) sleep(
	ctx context.Context,
	step sequence.Step,
	_ Scope,
) error {
	t.pause(ctx, orDefault(actionOf[disrupt.Sleep](step).MS, defaultSleepMS))
	return nil
}

func (t *turn) hang(
	ctx context.Context,
	_ sequence.Step,
	_ Scope,
) error {
	return t.hold(ctx)
}

func (t *turn) hold(
	ctx context.Context,
) error {
	t.screen().Line(holdNotice)
	<-ctx.Done()
	return ctx.Err()
}

func (t *turn) repeat(
	ctx context.Context,
	step sequence.Step,
	scope Scope,
) error {
	action := actionOf[sequence.Repeat](step)
	for range orDefault(action.Times, 1) {
		if err := t.play(ctx, action.Steps, scope); err != nil {
			return err
		}
	}
	return nil
}

func (t *turn) slowExit(
	_ context.Context,
	step sequence.Step,
	_ Scope,
) error {
	t.session.exitDelayMS = orDefault(actionOf[disrupt.Sleep](step).MS, defaultSlowExitMS)
	return nil
}

func (t *turn) loseSession(
	_ context.Context,
	_ sequence.Step,
	_ Scope,
) error {
	return t.session.config.Home.Refuse(t.session.config.ID)
}

func (t *turn) exit(
	_ context.Context,
	step sequence.Step,
	_ Scope,
) error {
	code := actionOf[disrupt.Exit](step).ExitCode()
	t.screen().Line(fmt.Sprintf("[exiting with %d]", code))
	return ExitError{Code: code}
}

func (t *turn) stopStep(
	ctx context.Context,
	step sequence.Step,
	scope Scope,
) error {
	action := actionOf[sequence.Stop](step)
	reply := t.lastText
	if action.Message != nil {
		reply = *action.Message
	}
	answer := t.announceStop(ctx, reply)
	err := t.play(ctx, action.After, scope)
	t.settle(answer)
	return err
}

func (t *turn) stop(
	ctx context.Context,
	reply string,
) {
	t.settle(t.announceStop(ctx, reply))
}

func (t *turn) announceStop(
	ctx context.Context,
	reply string,
) Answer {
	return t.emit(ctx, eventStop, "", t.wire().Stop(reply, t.session.background.Running()))
}

func (t *turn) settle(
	answer Answer,
) {
	t.ended = true
	if answer.BlocksStop() && answer.Reason != "" {
		t.session.queue(answer.Reason)
	}
}

func (t *turn) fail(
	ctx context.Context,
	step sequence.Step,
	_ Scope,
) error {
	action := actionOf[disrupt.Fail](step)
	failure := action.Kind
	if failure == "" {
		failure = action.Reason
	}
	t.emit(ctx, eventStopFailure, "", t.wire().StopFailure(failure, action.Detail, action.Message))
	t.screen().Line("[turn failed: " + action.Reason + "]")
	t.ended = true
	return nil
}

func (t *turn) garbage(
	ctx context.Context,
	step sequence.Step,
	_ Scope,
) error {
	action := actionOf[disrupt.Garbage](step)
	t.session.config.Emitter.EmitRoute(ctx, action.Event, []byte(action.Raw))
	return nil
}

func (t *turn) post(
	ctx context.Context,
	step sequence.Step,
	_ Scope,
) error {
	action := actionOf[utter.Post](step)
	frame := Payload{keySessionID: t.wire().SessionID}
	if action.Turn {
		frame[keyPromptID] = t.wire().PromptID
	}
	body, err := json.Marshal(frame.With(action.Body))
	if err != nil {
		return fmt.Errorf("post %s: %w", action.Event, err)
	}
	if action.Reply == 0 {
		t.session.config.Emitter.EmitRoute(ctx, action.Event, body)
		return nil
	}
	status := t.session.config.Emitter.RouteStatus(ctx, action.Event, body)
	if status == action.Reply {
		return nil
	}
	t.screen().Line(fmt.Sprintf("[post %s answered %d, wanted %d]", action.Event, status, action.Reply))
	return ExitError{Code: exitReplyMismatch}
}

func (t *turn) draft(
	_ context.Context,
	step sequence.Step,
	_ Scope,
) error {
	t.session.drafted = actionOf[utter.Draft](step)
	if composer := t.session.config.Script.Composer; composer != nil {
		paintComposer(t.screen(), composer.Ghost, t.session.drafted)
	}
	return nil
}

func (t *turn) join(
	_ context.Context,
	_ sequence.Step,
	_ Scope,
) error {
	t.session.joining = true
	return nil
}

func (t *turn) ignore(
	_ context.Context,
	_ sequence.Step,
	_ Scope,
) error {
	t.ended = true
	return nil
}

func (t *turn) quitStop(
	_ context.Context,
	step sequence.Step,
	_ Scope,
) error {
	reply := actionOf[inquiry.QuitStop](step).Message
	t.session.quitReply = &reply
	return nil
}

func (t *turn) release(
	_ context.Context,
	step sequence.Step,
	_ Scope,
) error {
	for _, id := range actionOf[disrupt.Release](step).Shells {
		t.session.background.Finish(id)
	}
	return nil
}
