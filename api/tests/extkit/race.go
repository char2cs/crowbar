package extkit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
)

const (
	raceConflict = "conflict"
	raceRacers   = 2
)

var (
	ErrRaceLostUpdate = errors.New("extkit: two writes pinned to one revision both succeeded")
	ErrRaceNoWinner   = errors.New("extkit: no write pinned to the current revision succeeded")
	ErrRaceRefusal    = errors.New("extkit: a losing write did not fail as a revision conflict")
	ErrRaceRevision   = errors.New("extkit: the stored revision did not advance by exactly one write")
)

type raceWrite struct {
	IfRevision uint64 `json:"if-revision"`
	Value      string `json:"value"`
}

func (s *HarnessSession) StorageRace(
	ctx context.Context,
	subject RerunSubject,
	write HarnessAction,
	read HarnessAction,
) (
	err error,
) {
	if err = s.ensureOn(ctx, subject); err != nil {
		return fmt.Errorf("storage race: %w", err)
	}
	before, err := s.storedRevision(ctx, subject.ID, read)
	if err != nil {
		return fmt.Errorf("storage race: %w", err)
	}
	if err = s.racedWrites(ctx, subject.ID, write, before); err != nil {
		return fmt.Errorf("storage race: %w", err)
	}
	after, err := s.storedRevision(ctx, subject.ID, read)
	if err != nil {
		return fmt.Errorf("storage race: %w", err)
	}
	if after != before+1 {
		return fmt.Errorf("revision %d to %d: %w", before, after, ErrRaceRevision)
	}
	return nil
}

func (s *HarnessSession) storedRevision(
	ctx context.Context,
	extension string,
	read HarnessAction,
) (
	revision uint64,
	err error,
) {
	value, err := s.Act(ctx, extension, read)
	if err != nil {
		return 0, err
	}
	if revision, err = strconv.ParseUint(value, 10, 64); err != nil {
		return 0, fmt.Errorf("read revision %q: %w", value, err)
	}
	return revision, nil
}

func (s *HarnessSession) racedWrites(
	ctx context.Context,
	extension string,
	write HarnessAction,
	revision uint64,
) (
	err error,
) {
	results := make(chan error, raceRacers)
	for _, value := range []string{"first", "second"} {
		racer := write
		if racer.Values, err = json.Marshal(raceWrite{IfRevision: revision, Value: value}); err != nil {
			return fmt.Errorf("encode write: %w", err)
		}
		go func() {
			_, actErr := s.Act(ctx, extension, racer)
			results <- actErr
		}()
	}
	return judged(<-results, <-results)
}

func judged(
	first error,
	second error,
) error {
	switch {
	case first == nil && second == nil:
		return ErrRaceLostUpdate
	case first != nil && second != nil:
		return errors.Join(ErrRaceNoWinner, first, second)
	case first != nil:
		return refusal(first)
	default:
		return refusal(second)
	}
}

func refusal(
	loser error,
) error {
	var refused *HarnessCallError
	if errors.As(loser, &refused) && refused.Code == raceConflict {
		return nil
	}
	return errors.Join(ErrRaceRefusal, loser)
}
