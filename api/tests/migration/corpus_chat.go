package migration

import "github.com/char2cs/crowbar/api/internal/domain"

type corpusChat struct {
	domain.Chat
	ParentID string `json:"parentId,omitempty"`
	Order    int    `json:"order"`
}
