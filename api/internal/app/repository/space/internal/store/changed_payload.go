package store

import "github.com/char2cs/crowbar/api/internal/domain/space"

type changedPayload struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Root         string `json:"root"`
	Order        int    `json:"order"`
	Emoji        string `json:"emoji,omitempty"`
	HasImage     bool   `json:"hasImage"`
	ImageVersion int64  `json:"imageVersion"`
	Theme        string `json:"theme,omitempty"`
}

func payloadOf(
	s space.Space,
) changedPayload {
	return changedPayload{
		ID:           s.ID,
		Name:         s.Name,
		Root:         s.Root,
		Order:        s.Order,
		Emoji:        s.Icon.Emoji,
		HasImage:     s.Icon.HasImage,
		ImageVersion: s.Icon.ImageVersion,
		Theme:        s.Theme,
	}
}
