package model_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
	ledgerconversation "github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/terminal"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

func TestThreadViewOf(t *testing.T) {
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	conversation := chat.Chat{
		ID: "t1", Title: "Fix", CreatedAt: created, Model: "m", Effort: "high",
		Surface: "chat", ProviderID: "claude", PermissionLevel: "ask",
	}
	pinned := conversation
	pinned.PermissionLevelExplicit = true
	runner := &model.ThreadRunnerFacts{
		ID: "r1", ProviderID: "codex", TerminalSession: "ts1",
		LaunchModel: "launch-m", LaunchEffort: "low",
	}
	reported := &model.ThreadRunnerFacts{
		ID: "r1", ReportedModel: "seen-m", LaunchModel: "launch-m", ReportedEffort: "max", LaunchEffort: "low",
	}
	tests := []struct {
		name   string
		source chat.Chat
		facts  model.ThreadFacts
		want   model.ThreadView
	}{
		{
			"idle thread without a runner",
			conversation,
			model.ThreadFacts{Space: "s1", Version: 4, Phase: "ready"},
			model.ThreadView{
				ID: "t1", Space: "s1", Title: "Fix", Surface: "chat", ActiveProviderID: "claude",
				Model: "m", Effort: "high", CreatedAt: created, Version: 4, Phase: "ready",
			},
		},
		{
			"permission level only when pinned",
			pinned,
			model.ThreadFacts{Space: "s1"},
			model.ThreadView{
				ID: "t1", Space: "s1", Title: "Fix", Surface: "chat", ActiveProviderID: "claude",
				Model: "m", Effort: "high", CreatedAt: created, PermissionLevel: "ask",
			},
		},
		{
			"live runner overrides provider and reports launch values",
			conversation,
			model.ThreadFacts{Space: "s1", LiveRunner: runner, Working: true},
			model.ThreadView{
				ID: "t1", Space: "s1", Title: "Fix", Surface: "chat", ActiveProviderID: "codex", Working: true,
				Model: "m", Effort: "high", CreatedAt: created, LiveRunnerID: "r1", TerminalSessionID: "ts1",
				LaunchModel: "launch-m", LaunchEffort: "low",
			},
		},
		{
			"reported model and attached session win",
			conversation,
			model.ThreadFacts{Space: "s1", LiveRunner: reported, AttachedSessionID: "attached"},
			model.ThreadView{
				ID: "t1", Space: "s1", Title: "Fix", Surface: "chat", ActiveProviderID: "",
				Model: "m", Effort: "high", CreatedAt: created, LiveRunnerID: "r1", TerminalSessionID: "attached",
				LaunchModel: "seen-m", LaunchEffort: "max",
			},
		},
		{
			"conversation, wait and pending move",
			conversation,
			model.ThreadFacts{
				Space:        "s1",
				Conversation: ledgerconversation.Conversation{Provider: "claude", SessionID: "c1", State: "bound"},
				TerminalWait: terminal.Wait{Waiting: true, Kind: terminal.WaitTrust},
				PendingMove:  &ledgermove.Move{RequestID: "r9", To: "f2"},
			},
			model.ThreadView{
				ID: "t1", Space: "s1", Title: "Fix", Surface: "chat", ActiveProviderID: "claude",
				Model: "m", Effort: "high", CreatedAt: created,
				Conversation: &model.ThreadConversationView{Provider: "claude", SessionID: "c1", State: "bound"},
				TerminalWait: &model.ThreadTerminalWaitView{Kind: terminal.WaitTrust},
				PendingMove:  &model.ThreadPendingMoveView{RequestID: "r9", Folder: "f2"},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.ThreadViewOf(tc.source, tc.facts))
		})
	}
}
