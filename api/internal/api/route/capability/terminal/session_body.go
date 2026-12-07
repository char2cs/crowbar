package terminal

import (
	"time"

	terminalaccess "github.com/char2cs/crowbar/api/internal/app/access/terminal"
)

type sessionBody struct {
	ID        string    `json:"id"`
	ChatID    string    `json:"chatId,omitempty"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

func bodiesOf(
	sessions []terminalaccess.Session,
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
