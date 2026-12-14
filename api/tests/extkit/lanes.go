package extkit

import (
	"context"
	"errors"
	"fmt"
	"time"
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

func (s *HarnessSession) Lanes(
	ctx context.Context,
	subject RerunSubject,
	slow HarnessAction,
	quick HarnessAction,
) (
	err error,
) {
	if err = s.ensureOn(ctx, subject); err != nil {
		return fmt.Errorf("lanes: %w", err)
	}
	space, err := s.seedSpace(ctx, subject)
	if err != nil {
		return fmt.Errorf("lanes: %w", err)
	}
	slow.SpaceID, quick.SpaceID = space, space
	if err = s.startedTogether(ctx, subject.ID, slow, quick); err != nil {
		return fmt.Errorf("lanes: started together: %w", err)
	}
	if err = s.thirdWaits(ctx, subject.ID, slow); err != nil {
		return fmt.Errorf("lanes: third call: %w", err)
	}
	return nil
}

func (s *HarnessSession) startedTogether(
	ctx context.Context,
	extension string,
	slow HarnessAction,
	quick HarnessAction,
) (
	err error,
) {
	slowCall := s.startCall(ctx, extension, slow)
	quickCall := s.startCall(ctx, extension, quick)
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

func (s *HarnessSession) thirdWaits(
	ctx context.Context,
	extension string,
	slow HarnessAction,
) (
	err error,
) {
	calls := make([]*lanesCall, laneThirdCalls)
	for index := range calls {
		calls[index] = s.startCall(ctx, extension, slow)
	}
	peak, err := s.watchInstances(ctx, extension, calls)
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

func (s *HarnessSession) watchInstances(
	ctx context.Context,
	extension string,
	calls []*lanesCall,
) (
	peak int,
	err error,
) {
	ticker := time.NewTicker(laneSample)
	defer ticker.Stop()
	for !allOver(calls) {
		current, readErr := s.counters(ctx, extension)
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
