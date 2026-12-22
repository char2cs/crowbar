package thread

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
)

type Thread struct {
	model.TreeThreadView
	SpaceID      string    `json:"spaceId"`
	Title        string    `json:"title"`
	Provider     string    `json:"provider,omitempty"`
	State        string    `json:"state"`
	LiveRunnerID string    `json:"liveRunnerId,omitempty"`
	CreatedAt    time.Time `json:"createdAt"`
	LastTurn     *Turn     `json:"lastTurn,omitempty"`
	PendingMove  string    `json:"pendingMove,omitempty"`
	MoveFailed   string    `json:"moveFailed,omitempty"`
}

func Of(
	view model.TreeThreadView,
	info threadview.Info,
) (
	held Thread,
) {
	held = Thread{
		TreeThreadView: view,
		SpaceID:        info.SpaceID,
		Title:          info.Title,
		Provider:       info.Provider,
		State:          string(info.State),
		LiveRunnerID:   info.LiveRunnerID,
		CreatedAt:      info.CreatedAt,
		PendingMove:    string(info.PendingMove),
		MoveFailed:     info.MoveFailed,
	}
	if info.LastTurn != nil {
		held.LastTurn = &Turn{ID: info.LastTurn.ID, Status: string(info.LastTurn.Status), Text: info.LastTurn.Text}
	}
	return held
}
