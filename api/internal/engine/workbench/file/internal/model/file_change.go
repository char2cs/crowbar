package model

import "github.com/char2cs/crowbar/api/internal/domain"

type FileChange struct {
	Type      FileChangeType           `json:"type"`
	Authority domain.DocumentAuthority `json:"authority"`
	Path      string                   `json:"path"`
	NewPath   string                   `json:"newPath,omitempty"`
}
