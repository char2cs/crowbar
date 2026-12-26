package storm

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/disrupt"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/link"
)

var (
	ErrUnsettled = errors.New("storm: request never settled before the deadline")
	ErrRejected  = errors.New("storm: request settled on a failure answer")
)

func Chaos(
	ctx context.Context,
	load disrupt.Workload,
) (
	outcome disrupt.Outcome,
	err error,
) {
	outcome.Answers = make([]client.Response, len(load.Requests))
	failures := make([]error, len(load.Requests)+1)
	var workers sync.WaitGroup
	for index, keyed := range load.Requests {
		workers.Go(func() {
			outcome.Answers[index], failures[index] = settle(ctx, load, keyed)
		})
	}
	outcome.Kills, failures[len(load.Requests)] = kill(ctx, load)
	workers.Wait()
	failures = append(failures, replayAll(ctx, load, outcome.Answers)...)
	return outcome, errors.Join(failures...)
}

func kill(
	ctx context.Context,
	load disrupt.Workload,
) (
	kills int,
	err error,
) {
	for _, gap := range load.Schedule.Gaps {
		if err = wait(ctx, gap); err != nil {
			return kills, fmt.Errorf("kill: %w", err)
		}
		if err = load.Host.Kill(ctx); err != nil {
			return kills, fmt.Errorf("kill: %w", err)
		}
		kills++
	}
	return kills, nil
}

func settle(
	ctx context.Context,
	load disrupt.Workload,
	keyed disrupt.Keyed,
) (
	answer client.Response,
	err error,
) {
	for {
		answer, err = link.Send(ctx, load.Caller, keyed.Request, keyed.Key)
		if err == nil && final(answer) {
			return answer, rejected(keyed, answer)
		}
		if waitErr := wait(ctx, load.Every); waitErr != nil {
			return answer, errors.Join(err, fmt.Errorf("settle %s %s: %w", keyed.Request.Method, keyed.Request.Path, errors.Join(ErrUnsettled, waitErr)))
		}
	}
}

func rejected(
	keyed disrupt.Keyed,
	answer client.Response,
) error {
	if answer.Status >= http.StatusOK && answer.Status < http.StatusMultipleChoices {
		return nil
	}
	return fmt.Errorf("settle %s %s: status %d %s: %w", keyed.Request.Method, keyed.Request.Path, answer.Status, answer.Body, ErrRejected)
}

func final(
	answer client.Response,
) bool {
	return answer.Status != http.StatusConflict && answer.Status < http.StatusInternalServerError
}

func replayAll(
	ctx context.Context,
	load disrupt.Workload,
	answers []client.Response,
) (
	failures []error,
) {
	for index, keyed := range load.Requests {
		again, err := link.Send(ctx, load.Caller, keyed.Request, keyed.Key)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		failures = append(failures, link.SameAnswer(answers[index], again))
	}
	return failures
}

func wait(
	ctx context.Context,
	gap time.Duration,
) error {
	timer := time.NewTimer(gap)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("wait: %w", ctx.Err())
	}
}
