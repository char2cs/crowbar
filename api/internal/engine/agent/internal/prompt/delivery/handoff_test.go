package delivery_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	modelsession "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/launch"
)

func TestHandoffAttachAssemblesTheConversationForTheNewCarrier(t *testing.T) {
	older, newer := time.Unix(100, 0), time.Unix(200, 0)
	tests := []struct {
		name         string
		planned      delivery.Plan
		turned       bool
		wantAssembly int
		wantResuming bool
		wantLeftAt   time.Time
		wantTalk     string
	}{
		{
			name:         "a fresh session gets the whole conversation",
			planned:      delivery.Plan{Provider: "claude"},
			wantAssembly: 1,
			wantTalk:     "earlier talk",
		},
		{
			name:         "a resumed session gets what it missed since it left",
			planned:      delivery.Plan{Provider: "claude", Resuming: true, Launch: launch.SessionLaunch{ResumeID: "s-1"}},
			wantAssembly: 1,
			wantResuming: true,
			wantLeftAt:   newer,
			wantTalk:     "earlier talk",
		},
		{
			name: "an outgoing runner that already turned needs no handoff",
			planned: delivery.Plan{
				Provider: "claude",
				Outgoing: modelsession.Runner{ID: world.RunnerOne, ProviderID: "claude"},
			},
			turned: true,
		},
		{
			name: "an outgoing runner of another provider is replaced with a handoff",
			planned: delivery.Plan{
				Provider: "claude",
				Outgoing: modelsession.Runner{ID: world.RunnerOne, ProviderID: "codex"},
			},
			turned:       true,
			wantAssembly: 1,
			wantTalk:     "earlier talk",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			w.Handoffs.Past = []domain.LedgerTurn{
				{Provider: "claude", SessionID: "s-1", At: older},
				{Provider: "claude", SessionID: "s-1", At: newer},
				{Provider: "claude", SessionID: "other", At: time.Unix(300, 0)},
			}
			if tc.turned {
				w.Append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: world.RunnerOne, Provider: "claude"})
			}

			got, err := delivery.NewHandoff(w.Ledger, w.Handoffs).Attach(t.Context(), world.ThreadID, tc.planned)

			require.NoError(t, err)
			assert.Equal(t, tc.wantTalk, got.Conversation)
			assert.Equal(t, tc.wantAssembly, w.Handoffs.Assembled)
			assert.Equal(t, tc.wantResuming, w.Handoffs.Resuming)
			assert.Equal(t, tc.wantLeftAt, w.Handoffs.LeftAt)
		})
	}
}
