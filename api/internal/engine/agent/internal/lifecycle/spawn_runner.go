package lifecycle

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	threadhold "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type SpawnRunner struct {
	holds       *threadhold.Holds
	phases      *phase.Phases
	records     SpawnRecords
	providers   SpawnProviders
	descriptors SpawnDescriptors
	prepare     *SpawnPrepare
	assemble    *SpawnAssemble
	launcher    *SpawnLauncher
	failure     *SpawnFailure
}

func NewSpawnRunner(
	holds *threadhold.Holds,
	phases *phase.Phases,
	records SpawnRecords,
	providers SpawnProviders,
	descriptors SpawnDescriptors,
	prepare *SpawnPrepare,
	assemble *SpawnAssemble,
	launcher *SpawnLauncher,
	failure *SpawnFailure,
) *SpawnRunner {
	return &SpawnRunner{
		holds: holds, phases: phases, records: records, providers: providers, descriptors: descriptors,
		prepare: prepare, assemble: assemble, launcher: launcher, failure: failure,
	}
}

func (s *SpawnRunner) Start(
	ctx context.Context,
	threadID string,
	providerID string,
) (
	string,
	error,
) {
	return s.underHold(ctx, threadID, "start runner", func(
		record threadrecord.Record,
	) (
		string,
		error,
	) {
		return s.startLocked(ctx, record, providerID)
	})
}

func (s *SpawnRunner) Open(
	ctx context.Context,
	threadID string,
	providerID string,
) (
	string,
	error,
) {
	return s.underHold(ctx, threadID, "open thread", func(
		record threadrecord.Record,
	) (
		string,
		error,
	) {
		return s.openLocked(ctx, record, providerID)
	})
}

func (s *SpawnRunner) Spawn(
	ctx context.Context,
	threadID string,
	providerID string,
	in SpawnInput,
) (
	string,
	error,
) {
	ctx = context.WithoutCancel(ctx)
	runnerID := newRunnerID(in.RunnerID)
	started, err := s.spawn(ctx, threadID, providerID, runnerID, in)
	s.failure.Record(ctx, threadID, runnerID, err)
	return started, err
}

func (s *SpawnRunner) spawn(
	ctx context.Context,
	threadID string,
	providerID string,
	runnerID string,
	in SpawnInput,
) (
	string,
	error,
) {
	prepared, err := s.prepare.Run(ctx, threadID, providerID, runnerID, in)
	if err != nil {
		return "", err
	}
	assembled, err := s.assemble.Run(ctx, prepared)
	if err != nil {
		return "", err
	}
	return s.launcher.Run(ctx, prepared, assembled)
}

func (s *SpawnRunner) underHold(
	ctx context.Context,
	threadID string,
	operation string,
	launch func(threadrecord.Record) (string, error),
) (
	string,
	error,
) {
	hold, _, err := s.holds.Acquire(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("lifecycle: %s: %w", operation, err)
	}
	defer hold.Release()
	record, err := s.records.Get(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("lifecycle: %s: thread: %w", operation, err)
	}
	return launch(record)
}

func (s *SpawnRunner) openLocked(
	ctx context.Context,
	record threadrecord.Record,
	providerID string,
) (
	string,
	error,
) {
	if err := s.providers.RequireEnabled(ctx, providerID); err != nil {
		return "", err
	}
	d, err := s.descriptors.Get(ctx, providerID)
	if err != nil {
		return "", err
	}
	if SurfaceForSpawn(d, record.Surface) != session.SurfaceTerminal {
		return "", nil
	}
	return s.startLocked(ctx, record, providerID)
}

func (s *SpawnRunner) startLocked(
	ctx context.Context,
	record threadrecord.Record,
	providerID string,
) (
	string,
	error,
) {
	defer s.phases.Enter(ctx, record.ID, phase.PhaseStarting)()
	return s.Spawn(ctx, record.ID, providerID, SpawnInput{})
}

func newRunnerID(
	preallocated string,
) string {
	if preallocated != "" {
		return preallocated
	}
	return uuid.NewString()
}
