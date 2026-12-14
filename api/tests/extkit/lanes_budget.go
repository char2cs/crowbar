package extkit

import (
	"context"
	"errors"
	"fmt"
)

const cpuLimit = "cpu"

var (
	ErrLimitIgnored   = errors.New("extkit: a call over its limit did not fail")
	ErrLimitAftermath = errors.New("extkit: a call over its limit did not end as the limits state")
)

func limitFaults() []string {
	return []string{FaultMemory, FaultLoop}
}

func (s *HarnessSession) Limits(
	ctx context.Context,
	subject RerunSubject,
) (
	err error,
) {
	if err = s.ensureOn(ctx, subject); err != nil {
		return fmt.Errorf("limits: %w", err)
	}
	for _, fault := range limitFaults() {
		if faultErr := s.overLimit(ctx, fault); faultErr != nil {
			err = errors.Join(err, fmt.Errorf("limits %s: %w", fault, faultErr))
		}
	}
	return err
}

func (s *HarnessSession) overLimit(
	ctx context.Context,
	fault string,
) (
	err error,
) {
	if err = s.RestartExtension(ctx, FaultyExtension); err != nil {
		return err
	}
	before, err := s.counters(ctx, FaultyExtension)
	if err != nil {
		return err
	}
	_, err = s.Trigger(ctx, fault)
	if err == nil {
		return ErrLimitIgnored
	}
	var refused *HarnessCallError
	if !errors.As(err, &refused) {
		return err
	}
	after, err := s.counters(ctx, FaultyExtension)
	if err != nil {
		return err
	}
	return aftermath(fault, before, after)
}

func aftermath(
	fault string,
	before lanesCounters,
	after lanesCounters,
) error {
	counted := after.Crashes == before.Crashes+1
	discarded := after.Instances == 0
	named := fault != FaultLoop || after.LastLimit == cpuLimit
	ended := counted && discarded
	if ended && named {
		return nil
	}
	return fmt.Errorf("crashes %d to %d, %d instances, last limit %q: %w", before.Crashes, after.Crashes, after.Instances, after.LastLimit, ErrLimitAftermath)
}
