package filechange

import (
	"github.com/char2cs/crowbar/api/internal/domain/document"
)

type Event struct {
	Type      Type               `json:"type"`
	Authority document.Authority `json:"authority"`
	Path      string             `json:"path"`
	NewPath   string             `json:"newPath,omitempty"`
	WsID      string             `json:"wsId"`
}
