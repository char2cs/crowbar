package model

import (
	"github.com/char2cs/crowbar/api/internal/domain/document"
)

type FileChange struct {
	Type      FileChangeType     `json:"type"`
	Authority document.Authority `json:"authority"`
	Path      string             `json:"path"`
	NewPath   string             `json:"newPath,omitempty"`
}
