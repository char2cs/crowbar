package lane

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/extkit/fault"
	"github.com/char2cs/crowbar/api/tests/extkit/lifecycle"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/session/client"
	"github.com/char2cs/crowbar/api/tests/extkit/subject"
)

const cpuLimit = "cpu"

var (
	ErrLimitIgnored   = errors.New("extkit: a call over its limit did not fail")
	ErrLimitAftermath = errors.New("extkit: a call over its limit did not end as the limits state")
)

func limitFaults() []string {
	return []string{fault.FaultMemory, fault.FaultLoop}
}

func Limits(
	ctx context.Context,
	s *session.Session,
	subj subject.Subject,
) (
	err error,
) {
	if err = lifecycle.EnsureOn(ctx, s, subj); err != nil {
		return fmt.Errorf("limits: %w", err)
	}
	for _, limit := range limitFaults() {
		if faultErr := overLimit(ctx, s, limit); faultErr != nil {
			err = errors.Join(err, fmt.Errorf("limits %s: %w", limit, faultErr))
		}
	}
	return err
}

func overLimit(
	ctx context.Context,
	s *session.Session,
	limit string,
) (
	err error,
) {
	if err = s.RestartExtension(ctx, fault.FaultyExtension); err != nil {
		return err
	}
	before, err := counters(ctx, s, fault.FaultyExtension)
	if err != nil {
		return err
	}
	_, err = fault.Trigger(ctx, s, limit)
	if err == nil {
		return ErrLimitIgnored
	}
	var refused *client.CallError
	if !errors.As(err, &refused) {
		return err
	}
	after, err := counters(ctx, s, fault.FaultyExtension)
	if err != nil {
		return err
	}
	return aftermath(limit, before, after)
}

func aftermath(
	limit string,
	before lanesCounters,
	after lanesCounters,
) error {
	counted := after.Crashes == before.Crashes+1
	discarded := after.Instances == 0
	named := limit != fault.FaultLoop || after.LastLimit == cpuLimit
	ended := counted && discarded
	if ended && named {
		return nil
	}
	return fmt.Errorf("crashes %d to %d, %d instances, last limit %q: %w", before.Crashes, after.Crashes, after.Instances, after.LastLimit, ErrLimitAftermath)
}
