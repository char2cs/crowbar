package threadview_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
	domainledgerconversation "github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	domainwait "github.com/char2cs/crowbar/api/internal/domain/terminal/wait"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/threadview"
	"github.com/char2cs/crowbar/api/internal/app/model/waitview"
)

func TestThreadViewOf(t *testing.T) {
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	conversation := chat.Chat{
		ID: "t1", Title: "Fix", CreatedAt: created, Model: "m", Effort: "high",
		Surface: "chat", ProviderID: "claude", PermissionLevel: "ask",
	}
	pinned := conversation
	pinned.PermissionLevelExplicit = true
	runner := &threadview.RunnerFacts{
		ID: "r1", ProviderID: "codex", TerminalSession: "ts1",
		LaunchModel: "launch-m", LaunchEffort: "low",
	}
	reported := &threadview.RunnerFacts{
		ID: "r1", ReportedModel: "seen-m", LaunchModel: "launch-m", ReportedEffort: "max", LaunchEffort: "low",
	}
	tests := []struct {
		name   string
		source chat.Chat
		facts  threadview.Facts
		want   threadview.View
	}{
		{
			"idle thread without a runner",
			conversation,
			threadview.Facts{Space: "s1", Version: 4, Phase: "ready"},
			threadview.View{
				ID: "t1", Space: "s1", Title: "Fix", Surface: "chat", ActiveProviderID: "claude",
				Model: "m", Effort: "high", CreatedAt: created, Version: 4, Phase: "ready",
			},
		},
		{
			"permission level only when pinned",
			pinned,
			threadview.Facts{Space: "s1"},
			threadview.View{
				ID: "t1", Space: "s1", Title: "Fix", Surface: "chat", ActiveProviderID: "claude",
				Model: "m", Effort: "high", CreatedAt: created, PermissionLevel: "ask",
			},
		},
		{
			"live runner overrides provider and reports launch values",
			conversation,
			threadview.Facts{Space: "s1", LiveRunner: runner, Working: true},
			threadview.View{
				ID: "t1", Space: "s1", Title: "Fix", Surface: "chat", ActiveProviderID: "codex", Working: true,
				Model: "m", Effort: "high", CreatedAt: created, LiveRunnerID: "r1", TerminalSessionID: "ts1",
				LaunchModel: "launch-m", LaunchEffort: "low",
			},
		},
		{
			"reported model and attached session win",
			conversation,
			threadview.Facts{Space: "s1", LiveRunner: reported, AttachedSessionID: "attached"},
			threadview.View{
				ID: "t1", Space: "s1", Title: "Fix", Surface: "chat", ActiveProviderID: "",
				Model: "m", Effort: "high", CreatedAt: created, LiveRunnerID: "r1", TerminalSessionID: "attached",
				LaunchModel: "seen-m", LaunchEffort: "max",
			},
		},
		{
			"conversation, wait and pending move",
			conversation,
			threadview.Facts{
				Space:        "s1",
				Conversation: domainledgerconversation.Conversation{Provider: "claude", SessionID: "c1", State: "bound"},
				TerminalWait: domainwait.State{Waiting: true, Kind: domainwait.Trust},
				PendingMove:  &move.Move{RequestID: "r9", To: "f2"},
			},
			threadview.View{
				ID: "t1", Space: "s1", Title: "Fix", Surface: "chat", ActiveProviderID: "claude",
				Model: "m", Effort: "high", CreatedAt: created,
				Conversation: &threadview.ConversationView{Provider: "claude", SessionID: "c1", State: "bound"},
				TerminalWait: &waitview.View{Kind: domainwait.Trust},
				PendingMove:  &threadview.PendingMoveView{RequestID: "r9", Folder: "f2"},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, threadview.ViewOf(tc.source, tc.facts))
		})
	}
}
