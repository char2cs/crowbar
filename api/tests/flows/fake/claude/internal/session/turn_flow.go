package session

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/hook"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/host"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/payload"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/wire"

	"github.com/char2cs/crowbar/api/tests/flows/fake/disrupt"
	"github.com/char2cs/crowbar/api/tests/flows/fake/inquiry"
	"github.com/char2cs/crowbar/api/tests/flows/fake/sequence"
	"github.com/char2cs/crowbar/api/tests/flows/fake/utter"
)

const (
	defaultSleepMS    = 1000
	defaultSlowExitMS = 4000
	holdNotice        = "[holding: this turn runs until it is stopped]"
)

func (t *turn) sleep(
	ctx context.Context,
	step sequence.Step,
	_ payload.Scope,
) error {
	t.pause(ctx, orDefault(actionOf[disrupt.Sleep](step).MS, defaultSleepMS))
	return nil
}

func (t *turn) hang(
	ctx context.Context,
	_ sequence.Step,
	_ payload.Scope,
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

func (t *turn) holdUntil(
	ctx context.Context,
	step sequence.Step,
	_ payload.Scope,
) error {
	return t.session.config.Input.Await(ctx, actionOf[disrupt.Hold](step).Until)
}

func (t *turn) repeat(
	ctx context.Context,
	step sequence.Step,
	scope payload.Scope,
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
	_ payload.Scope,
) error {
	t.session.exitDelayMS = orDefault(actionOf[disrupt.Sleep](step).MS, defaultSlowExitMS)
	return nil
}

func (t *turn) loseSession(
	_ context.Context,
	_ sequence.Step,
	_ payload.Scope,
) error {
	return t.session.config.Home.Refuse(t.session.config.ID)
}

func (t *turn) exit(
	_ context.Context,
	step sequence.Step,
	_ payload.Scope,
) error {
	code := actionOf[disrupt.Exit](step).ExitCode()
	t.screen().Line(fmt.Sprintf("[exiting with %d]", code))
	return host.ExitError{Code: code}
}

func (t *turn) stopStep(
	ctx context.Context,
	step sequence.Step,
	scope payload.Scope,
) error {
	action := actionOf[sequence.Stop](step)
	reply := t.lastText
	if action.Message != nil {
		reply = *action.Message
	}
	answer, err := t.announceStop(ctx, reply)
	if err != nil {
		return err
	}
	err = t.play(ctx, action.After, scope)
	t.settle(answer)
	return err
}

func (t *turn) stop(
	ctx context.Context,
	reply string,
) error {
	answer, err := t.announceStop(ctx, reply)
	if err == nil {
		t.settle(answer)
	}
	return err
}

func (t *turn) announceStop(
	ctx context.Context,
	reply string,
) (
	hook.Answer,
	error,
) {
	t.session.handover.announcing.Wait()
	if err := t.showLine(ctx); err != nil {
		return hook.Answer{}, err
	}
	return t.emit(ctx, wire.EventStop, "", t.wire().Stop(reply, t.session.background.Running())), nil
}

func (t *turn) showLine(
	ctx context.Context,
) error {
	line := t.session.config.Line
	if line == nil {
		return nil
	}
	line.Leave(t.session.Drafted)
	return line.Settle(ctx)
}

func (t *turn) settle(
	answer hook.Answer,
) {
	t.ended = true
	if answer.BlocksStop() && answer.Reason != "" {
		t.session.queue(answer.Reason)
	}
}

func (t *turn) fail(
	ctx context.Context,
	step sequence.Step,
	_ payload.Scope,
) error {
	action := actionOf[disrupt.Fail](step)
	failure := action.Kind
	if failure == "" {
		failure = action.Reason
	}
	if err := t.showLine(ctx); err != nil {
		return err
	}
	t.emit(ctx, wire.EventStopFailure, "", t.wire().StopFailure(failure, action.Detail, action.Message))
	t.screen().Line("[turn failed: " + action.Reason + "]")
	t.ended = true
	return nil
}

func (t *turn) garbage(
	ctx context.Context,
	step sequence.Step,
	_ payload.Scope,
) error {
	action := actionOf[disrupt.Garbage](step)
	t.session.config.Emitter.EmitRoute(ctx, action.Event, []byte(action.Raw))
	return nil
}

func (t *turn) Post(
	ctx context.Context,
	step sequence.Step,
	_ payload.Scope,
) error {
	action := actionOf[utter.Post](step)
	frame := payload.Payload{wire.KeySessionID: t.wire().SessionID}
	if action.Turn {
		frame[wire.KeyPromptID] = t.wire().PromptID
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
	return host.ExitError{Code: host.ExitReplyMismatch}
}

func (t *turn) draft(
	ctx context.Context,
	step sequence.Step,
	_ payload.Scope,
) error {
	t.session.Drafted = actionOf[utter.Draft](step)
	return t.showLine(ctx)
}

func (t *turn) join(
	_ context.Context,
	_ sequence.Step,
	_ payload.Scope,
) error {
	t.session.joining = true
	return nil
}

func (t *turn) ignore(
	_ context.Context,
	_ sequence.Step,
	_ payload.Scope,
) error {
	t.ended = true
	return nil
}

func (t *turn) quitStop(
	_ context.Context,
	step sequence.Step,
	_ payload.Scope,
) error {
	reply := actionOf[inquiry.QuitStop](step).Message
	t.session.quitReply = &reply
	return nil
}

func (t *turn) release(
	_ context.Context,
	step sequence.Step,
	_ payload.Scope,
) error {
	for _, id := range actionOf[disrupt.Release](step).Shells {
		t.session.background.Finish(id)
	}
	return nil
}
