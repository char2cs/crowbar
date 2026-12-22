package lanes

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/tests/extkit/lifecycle"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/space"
	"github.com/char2cs/crowbar/api/tests/extkit/subject"
)

const (
	laneWait        = 150 * time.Millisecond
	laneGrace       = 150 * time.Millisecond
	laneSample      = 10 * time.Millisecond
	laneInstanceCap = 3
	laneThirdCalls  = 3
)

var (
	ErrLaneWait       = errors.New("extkit: a call did not get an instance within the lane wait")
	ErrLaneBlocked    = errors.New("extkit: a call waited for another call to finish")
	ErrLaneOvercommit = errors.New("extkit: more live instances than the user and background lanes may hold")
)

func Lanes(
	ctx context.Context,
	s *session.Session,
	subj subject.Subject,
	slow session.Action,
	quick session.Action,
) (
	err error,
) {
	if err = lifecycle.EnsureOn(ctx, s, subj); err != nil {
		return fmt.Errorf("lanes: %w", err)
	}
	spaceID, err := space.SeedSpace(ctx, s, subj)
	if err != nil {
		return fmt.Errorf("lanes: %w", err)
	}
	slow.SpaceID, quick.SpaceID = spaceID, spaceID
	if err = startedTogether(ctx, s, subj.ID, slow, quick); err != nil {
		return fmt.Errorf("lanes: started together: %w", err)
	}
	if err = thirdWaits(ctx, s, subj.ID, slow); err != nil {
		return fmt.Errorf("lanes: third call: %w", err)
	}
	return nil
}

func startedTogether(
	ctx context.Context,
	s *session.Session,
	extension string,
	slow session.Action,
	quick session.Action,
) (
	err error,
) {
	slowCall := startCall(ctx, s, extension, slow)
	quickCall := startCall(ctx, s, extension, quick)
	<-slowCall.done
	<-quickCall.done
	if err = errors.Join(slowCall.err, quickCall.err); err != nil {
		return err
	}
	if !quickCall.finished.Before(slowCall.finished) {
		return ErrLaneBlocked
	}
	if quickCall.latency() > laneWait+laneGrace {
		return fmt.Errorf("quick call took %s: %w", quickCall.latency(), ErrLaneWait)
	}
	return nil
}

func thirdWaits(
	ctx context.Context,
	s *session.Session,
	extension string,
	slow session.Action,
) (
	err error,
) {
	calls := make([]*lanesCall, laneThirdCalls)
	for index := range calls {
		calls[index] = startCall(ctx, s, extension, slow)
	}
	peak, err := watchInstances(ctx, s, extension, calls)
	if err != nil {
		return err
	}
	for _, call := range calls {
		err = errors.Join(err, call.err)
	}
	if err != nil {
		return err
	}
	return admitted(peak)
}

func admitted(
	peak int,
) error {
	if peak > laneInstanceCap {
		return fmt.Errorf("%d live instances: %w", peak, ErrLaneOvercommit)
	}
	if peak < laneInstanceCap {
		return fmt.Errorf("%d live instances: %w", peak, ErrLaneWait)
	}
	return nil
}

func watchInstances(
	ctx context.Context,
	s *session.Session,
	extension string,
	calls []*lanesCall,
) (
	peak int,
	err error,
) {
	ticker := time.NewTicker(laneSample)
	defer ticker.Stop()
	for !allOver(calls) {
		current, readErr := counters(ctx, s, extension)
		if readErr != nil {
			return 0, readErr
		}
		peak = max(peak, current.Instances)
		select {
		case <-ctx.Done():
			return 0, fmt.Errorf("watch %s: %w", extension, ctx.Err())
		case <-ticker.C:
		}
	}
	return peak, nil
}
