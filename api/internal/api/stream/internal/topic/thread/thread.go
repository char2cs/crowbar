package thread

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/app/model/folderview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
)

type Thread struct {
	folderview.ThreadView
	SpaceID      string    `json:"spaceId"`
	Title        string    `json:"title"`
	Provider     string    `json:"provider,omitempty"`
	State        string    `json:"state"`
	Asking       bool      `json:"asking,omitempty"`
	LiveRunnerID string    `json:"liveRunnerId,omitempty"`
	CreatedAt    time.Time `json:"createdAt"`
	LastTurn     *Turn     `json:"lastTurn,omitempty"`
	PendingMove  string    `json:"pendingMove,omitempty"`
	MovingTo     *Place    `json:"movingTo,omitempty"`
	MoveFailed   string    `json:"moveFailed,omitempty"`
}

func Of(
	view folderview.ThreadView,
	info threadview.Info,
) (
	held Thread,
) {
	held = Thread{
		ThreadView:   view,
		SpaceID:      info.SpaceID,
		Title:        info.Title,
		Provider:     info.Provider,
		State:        string(info.State),
		Asking:       info.Asking,
		LiveRunnerID: info.LiveRunnerID,
		CreatedAt:    info.CreatedAt,
		PendingMove:  string(info.PendingMove),
		MovingTo:     placeOf(view, info.MovingTo),
		MoveFailed:   info.MoveFailed,
	}
	if info.LastTurn != nil {
		held.LastTurn = &Turn{ID: info.LastTurn.ID, Status: string(info.LastTurn.Status), Text: info.LastTurn.Text}
	}
	return held
}
