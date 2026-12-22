package model

import (
	"cmp"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
)

type ThreadView struct {
	ID                string                  `json:"id"`
	Space             string                  `json:"spaceId"`
	Title             string                  `json:"title"`
	LiveRunnerID      string                  `json:"liveRunnerId"`
	TerminalSessionID string                  `json:"terminalSessionId"`
	Surface           string                  `json:"surface,omitempty"`
	ActiveProviderID  string                  `json:"activeProviderId"`
	Working           bool                    `json:"working"`
	TerminalWait      *ThreadTerminalWaitView `json:"terminalWait,omitempty"`
	Model             string                  `json:"model,omitempty"`
	Effort            string                  `json:"effort,omitempty"`
	PermissionLevel   string                  `json:"permissionLevel,omitempty"`
	LaunchModel       string                  `json:"launchModel,omitempty"`
	LaunchEffort      string                  `json:"launchEffort,omitempty"`
	CreatedAt         time.Time               `json:"createdAt"`
	Version           int64                   `json:"version"`
	Phase             string                  `json:"phase"`
	Conversation      *ThreadConversationView `json:"conversation,omitempty"`
	PendingMove       *ThreadPendingMoveView  `json:"pendingMove,omitempty"`
	State             string                  `json:"state,omitempty"`
	Reason            string                  `json:"reason,omitempty"`
}

func ThreadViewOf(
	source chat.Chat,
	facts ThreadFacts,
) (
	view ThreadView,
) {
	view = ThreadView{
		ID:               source.ID,
		Space:            facts.Space,
		Title:            source.Title,
		Surface:          source.Surface,
		ActiveProviderID: source.ProviderID,
		Working:          facts.Working,
		TerminalWait:     ThreadTerminalWaitViewOf(facts.TerminalWait),
		Model:            source.Model,
		Effort:           source.Effort,
		PermissionLevel:  pinnedPermissionLevel(source),
		CreatedAt:        source.CreatedAt,
		Version:          facts.Version,
		Phase:            facts.Phase,
		Conversation:     ThreadConversationViewOf(facts.Conversation),
		PendingMove:      ThreadPendingMoveViewOf(facts.PendingMove),
	}
	if facts.LiveRunner != nil {
		view.applyRunner(*facts.LiveRunner, facts.AttachedSessionID)
	}
	return view
}

func (v *ThreadView) applyRunner(
	runner ThreadRunnerFacts,
	attachedSessionID string,
) {
	v.LiveRunnerID = runner.ID
	v.ActiveProviderID = runner.ProviderID
	v.TerminalSessionID = cmp.Or(attachedSessionID, runner.TerminalSession)
	v.LaunchModel = cmp.Or(runner.ReportedModel, runner.LaunchModel)
	v.LaunchEffort = cmp.Or(runner.ReportedEffort, runner.LaunchEffort)
}

func pinnedPermissionLevel(
	source chat.Chat,
) string {
	if !source.PermissionLevelExplicit {
		return ""
	}
	return source.PermissionLevel
}
