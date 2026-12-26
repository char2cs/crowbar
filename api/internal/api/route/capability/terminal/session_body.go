package terminal

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/app/access/terminal/roster"
)

type sessionBody struct {
	ID        string    `json:"id"`
	ChatID    string    `json:"chatId,omitempty"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

func bodiesOf(
	sessions []roster.Session,
	chatID string,
	now time.Time,
) (
	bodies []sessionBody,
) {
	bodies = make([]sessionBody, 0, len(sessions))
	for _, s := range sessions {
		bodies = append(bodies, sessionBody{
			ID:        s.ID,
			ChatID:    chatID,
			Status:    s.State,
			CreatedAt: now,
		})
	}
	return bodies
}
