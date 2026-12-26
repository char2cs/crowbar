package session

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelrunner "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const startCleared = "cleared"

type resumeSessioning struct {
	announcer  ResumeSessionAnnouncer
	settle     func(ctx context.Context, threadID string, decide func(ledger.State) ([]ledger.Row, error))
	retirer    runnerdep.TurnRetirer
	endOffLock func(ctx context.Context, runner model.Runner, cause string)
	agents     port.HookAgents
	live       table.Table[runnerexit.Exit]
	touch      progress.Snapshots
}

func NewResumeSessions(
	announcer ResumeSessionAnnouncer,
	settle func(ctx context.Context, threadID string, decide func(ledger.State) ([]ledger.Row, error)),
	retirer runnerdep.TurnRetirer,
	endOffLock func(ctx context.Context, runner model.Runner, cause string),
	agents port.HookAgents,
	live table.Table[runnerexit.Exit],
	touch progress.Snapshots,
) ResumeSessions {
	return &resumeSessioning{
		announcer: announcer, settle: settle, retirer: retirer, endOffLock: endOffLock, agents: agents, live: live, touch: touch,
	}
}

func (s *resumeSessioning) HandleSessionStart(
	ctx context.Context,
	runner model.Runner,
	event canonical.Event,
) error {
	if event.SessionID == "" {
		return nil
	}
	rows, err := s.announce(ctx, runner, event)
	if err != nil {
		return fmt.Errorf("lifecycle: announce session: %w", err)
	}
	switch changeOf(rows) {
	case sessionChanged:
		s.leave(ctx, runner)
	case sessionConflicted:
		s.endOffLock(ctx, runner, model.AgentExitDisplaced)
		return nil
	case sessionUnchanged:
	}
	s.reportLaunch(ctx, runner.ID, event.Model, event.Effort)
	return nil
}

func (s *resumeSessioning) announce(
	ctx context.Context,
	runner model.Runner,
	event canonical.Event,
) (
	[]ledger.Row,
	error,
) {
	if event.Reason == startCleared {
		return s.announcer.AnnounceCleared(ctx, runner.CurrentChatID, runner.ProviderID, event.SessionID)
	}
	return s.announcer.Announce(ctx, runner.CurrentChatID, runner.ProviderID, event.SessionID, "")
}

func (s *resumeSessioning) Origin(
	threadID string,
	providerID string,
	relayID string,
) protocol.ApidriverOrigin {
	return func() func(string) {
		return s.opened(threadID, providerID, relayID)
	}
}

func (s *resumeSessioning) opened(
	threadID string,
	providerID string,
	relayID string,
) func(string) {
	return func(sessionID string) {
		s.bindOpened(threadID, providerID, relayID, sessionID)
	}
}

func (s *resumeSessioning) bindOpened(
	threadID string,
	providerID string,
	relayID string,
	sessionID string,
) {
	if sessionID == "" {
		return
	}
	if _, err := s.announcer.Announce(context.Background(), threadID, providerID, sessionID, relayID); err != nil {
		slog.Warn("lifecycle: api transport: bind the session it opened",
			"thread_id", threadID, "provider", providerID, "err", err)
	}
}

func (s *resumeSessioning) reportLaunch(
	ctx context.Context,
	runnerID string,
	reportedModel string,
	reportedEffort string,
) {
	if reportedModel == "" && reportedEffort == "" {
		return
	}
	reported, ok := s.live.Update(runnerID, func(runner *model.Runner) {
		runner.ReportedModel = cmp.Or(reportedModel, runner.ReportedModel)
		runner.ReportedEffort = cmp.Or(reportedEffort, runner.ReportedEffort)
	})
	if ok {
		s.touch.Touch(ctx, reported.CurrentChatID)
	}
}

func (s *resumeSessioning) leave(
	ctx context.Context,
	runner model.Runner,
) {
	threadID := runner.CurrentChatID
	command := s.commandOf(ctx, runner)
	s.settle(ctx, threadID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		salvaged, err := s.retirer.ExitRows(st, threadID, runner.ID)
		if err != nil {
			return nil, err
		}
		left, err := modelrunner.Leave(st, runner.ID, command)
		return append(salvaged, left...), err
	})
	s.retirer.Retire(threadID, runner.ID)
}

func (s *resumeSessioning) commandOf(
	ctx context.Context,
	runner model.Runner,
) func(string) bool {
	agent, err := s.agents.HookAgent(ctx, runner)
	if err != nil {
		return nil
	}
	return agent.Prompts.PromptIsCommand
}
