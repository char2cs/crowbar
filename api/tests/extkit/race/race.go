package race

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/char2cs/crowbar/api/tests/extkit/install"
	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/session/client"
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

func StorageRace(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
	request session.Action,
	read session.Action,
) (
	err error,
) {
	if err = install.EnsureOn(ctx, s, subj); err != nil {
		return fmt.Errorf("storage race: %w", err)
	}
	before, err := storedRevision(ctx, s, subj.ID, read)
	if err != nil {
		return fmt.Errorf("storage race: %w", err)
	}
	if err = racedWrites(ctx, s, subj.ID, request, before); err != nil {
		return fmt.Errorf("storage race: %w", err)
	}
	after, err := storedRevision(ctx, s, subj.ID, read)
	if err != nil {
		return fmt.Errorf("storage race: %w", err)
	}
	if after != before+1 {
		return fmt.Errorf("revision %d to %d: %w", before, after, ErrRaceRevision)
	}
	return nil
}

func storedRevision(
	ctx context.Context,
	s *session.Session,
	extension string,
	read session.Action,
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

func racedWrites(
	ctx context.Context,
	s *session.Session,
	extension string,
	request session.Action,
	revision uint64,
) (
	err error,
) {
	results := make(chan error, raceRacers)
	for _, value := range []string{"first", "second"} {
		racer := request
		if racer.Values, err = json.Marshal(write{IfRevision: revision, Value: value}); err != nil {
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
	var refused *client.CallError
	if errors.As(loser, &refused) && refused.Code == raceConflict {
		return nil
	}
	return errors.Join(ErrRaceRefusal, loser)
}
