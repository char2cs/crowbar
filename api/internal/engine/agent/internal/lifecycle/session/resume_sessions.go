package session

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const startCleared = "cleared"

type ResumeSessions struct {
	announcer ResumeSessionAnnouncer
	settler   ResumePromptSettler
	retirer   runner.TurnRetirer
	ender     runner.Ender
	agents    port.HookAgents
	Live      *live.RunnerLive
	touch     thread.LiveSnapshots
}

func NewResumeSessions(
	announcer ResumeSessionAnnouncer,
	settler ResumePromptSettler,
	retirer runner.TurnRetirer,
	ender runner.Ender,
	agents port.HookAgents,
	live *live.RunnerLive,
	touch thread.LiveSnapshots,
) *ResumeSessions {
	return &ResumeSessions{
		announcer: announcer, settler: settler, retirer: retirer, ender: ender, agents: agents, Live: live, touch: touch,
	}
}

func (s *ResumeSessions) HandleSessionStart(
	ctx context.Context,
	runner model.Runner,
	event model.CanonicalEvent,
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
		s.ender.EndOffLock(ctx, runner, model.AgentExitDisplaced)
		return nil
	case sessionUnchanged:
	}
	s.reportLaunch(ctx, runner.ID, event.Model, event.Effort)
	return nil
}

func (s *ResumeSessions) announce(
	ctx context.Context,
	runner model.Runner,
	event model.CanonicalEvent,
) (
	[]ledger.Row,
	error,
) {
	if event.Reason == startCleared {
		return s.announcer.AnnounceCleared(ctx, runner.CurrentChatID, runner.ProviderID, event.SessionID)
	}
	return s.announcer.Announce(ctx, runner.CurrentChatID, runner.ProviderID, event.SessionID, "")
}

func (s *ResumeSessions) Origin(
	threadID string,
	providerID string,
	relayID string,
) protocol.ApidriverOrigin {
	return func() func(string) {
		return s.opened(threadID, providerID, relayID)
	}
}

func (s *ResumeSessions) opened(
	threadID string,
	providerID string,
	relayID string,
) func(string) {
	return func(sessionID string) {
		s.bindOpened(threadID, providerID, relayID, sessionID)
	}
}

func (s *ResumeSessions) bindOpened(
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

func (s *ResumeSessions) reportLaunch(
	ctx context.Context,
	runnerID string,
	reportedModel string,
	reportedEffort string,
) {
	if reportedModel == "" && reportedEffort == "" {
		return
	}
	reported, ok := s.Live.Update(runnerID, func(runner *model.Runner) {
		runner.ReportedModel = cmp.Or(reportedModel, runner.ReportedModel)
		runner.ReportedEffort = cmp.Or(reportedEffort, runner.ReportedEffort)
	})
	if ok {
		s.touch.Touch(ctx, reported.CurrentChatID)
	}
}

func (s *ResumeSessions) leave(
	ctx context.Context,
	runner model.Runner,
) {
	threadID := runner.CurrentChatID
	command := s.commandOf(ctx, runner)
	s.settler.Settle(ctx, threadID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		salvaged, err := s.retirer.ExitRows(st, threadID, runner.ID)
		if err != nil {
			return nil, err
		}
		left, err := ledger.Leave(st, runner.ID, command)
		return append(salvaged, left...), err
	})
	s.retirer.Retire(threadID, runner.ID)
}

func (s *ResumeSessions) commandOf(
	ctx context.Context,
	runner model.Runner,
) func(string) bool {
	agent, err := s.agents.HookAgent(ctx, runner)
	if err != nil {
		return nil
	}
	return agent.Prompts.PromptIsCommand
}
