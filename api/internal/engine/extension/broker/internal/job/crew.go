package job

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/job/internal/hide"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/job/internal/keep"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/job/internal/program"
	brokernet "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/net"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/secret"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/slot"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/work"
)

type crew struct {
	env      []string
	resolver resolver
	runner   program.Runner
	secrets  secret.Keychain
	shelf    Shelf
	streamer brokernet.Streamer
	timer    clock.Source
	slots    slot.Table
}

func (c *crew) Run(
	ctx context.Context,
	order work.Order,
	started func(),
) (
	result work.Result,
) {
	kept, err := c.shelf.Open(order.Owner, order.Key)
	if err != nil {
		return failed(err)
	}
	result = c.perform(ctx, order, kept, started)
	result.OutputBytes, result.LogBytes, err = kept.Close()
	return spoiled(result, err)
}

func (c *crew) perform(
	ctx context.Context,
	order work.Order,
	kept keep.Kept,
	started func(),
) (
	result work.Result,
) {
	ordered, err := secretsOf(order)
	if err != nil {
		return failed(err)
	}
	values, err := c.values(order, ordered)
	if err != nil {
		return failed(err)
	}
	output, log := hide.New(values, kept.Output()), hide.New(values, kept.Log())
	result = c.labour(ctx, order, values, program.Streams{Output: output, Log: log, Started: started})
	result = spoiled(result, errors.Join(output.Close(), log.Close()))
	return scrubbed(result, values)
}

func (c *crew) labour(
	ctx context.Context,
	order work.Order,
	values []string,
	streams program.Streams,
) (
	result work.Result,
) {
	if order.Web != nil {
		return c.web(ctx, order, values, streams)
	}
	return c.program(ctx, order, values, streams)
}

func (c *crew) values(
	order work.Order,
	ordered []work.Secret,
) (
	values []string,
	err error,
) {
	for _, each := range ordered {
		value, found, err := c.secrets.Get(string(order.Owner), each.Item)
		if err != nil {
			return nil, fmt.Errorf("read the keychain item %s: %w", each.Item, err)
		}
		if !found {
			return nil, fault.NotFound{What: "the keychain has no item named " + each.Item}
		}
		values = append(values, value)
	}
	return values, nil
}

func secretsOf(
	order work.Order,
) (
	ordered []work.Secret,
	err error,
) {
	onePiece := (order.Program == nil) != (order.Web == nil)
	if !onePiece {
		return nil, fault.Invalid{Reason: "a job is one program or one web request"}
	}
	if order.Program != nil {
		return order.Program.Secrets, nil
	}
	return order.Web.Secrets, nil
}

func scrubbed(
	result work.Result,
	values []string,
) work.Result {
	said := &bytes.Buffer{}
	writer := hide.New(values, said)
	_, err := io.WriteString(writer, result.Reason)
	if errors.Join(err, writer.Close()) != nil {
		said.Reset()
	}
	result.Reason = said.String()
	return result
}

func judge(
	ctx context.Context,
	limit time.Duration,
	exit program.Exit,
	err error,
) (
	result work.Result,
) {
	overran := exit.Stopped && errors.Is(context.Cause(ctx), context.DeadlineExceeded)
	switch {
	case errors.Is(err, keep.ErrFull):
		return failed(tooMuch())
	case overran:
		return timedOut(limit)
	case exit.Stopped:
		return cancelled()
	case err != nil:
		return failed(err)
	default:
		return ended(exit)
	}
}

func timedOut(
	limit time.Duration,
) work.Result {
	return work.Result{Outcome: work.TimedOut, Reason: fmt.Sprintf("ran longer than its time limit of %s", limit)}
}

func cancelled() work.Result {
	return work.Result{Outcome: work.Cancelled, Reason: "cancelled"}
}

func ended(
	exit program.Exit,
) work.Result {
	if exit.Signal != "" {
		return work.Result{Outcome: work.Failed, Reason: "ended by signal " + exit.Signal}
	}
	if exit.Code != 0 {
		return work.Result{Outcome: work.Failed, Code: &exit.Code, Reason: fmt.Sprintf("exited with code %d", exit.Code)}
	}
	return work.Result{Outcome: work.Done, Code: &exit.Code}
}

func failed(
	err error,
) work.Result {
	return work.Result{Outcome: work.Failed, Reason: err.Error()}
}

func spoiled(
	result work.Result,
	err error,
) work.Result {
	explained := result.Outcome != work.Done && result.Reason != ""
	if err == nil || explained {
		return result
	}
	if errors.Is(err, keep.ErrFull) {
		err = tooMuch()
	}
	result.Outcome, result.Reason = work.Failed, err.Error()
	return result
}

func tooMuch() error {
	return fmt.Errorf("it printed more than the %d MiB Crowbar keeps of one job", quota.JobOutputMax/ceiling.Mib)
}
