package deliver

import (
	"fmt"
	"path/filepath"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
)

type promptFiles struct {
	files attachment.Service
	paths env.Paths
	home  string
}

func NewPromptFiles(
	files attachment.Service,
	paths env.Paths,
	home string,
) interface {
	Keep(threadID, name string, data []byte) (path string, err error)
} {
	return promptFiles{files: files, paths: paths, home: home}
}

func (p promptFiles) Keep(
	threadID string,
	name string,
	data []byte,
) (
	path string,
	err error,
) {
	stored, err := p.files.Upload(threadID, uuid.NewString(), name, data)
	if err != nil {
		return "", fmt.Errorf("agent: keep %s for thread %s: %w", name, threadID, err)
	}
	return filepath.ToSlash(filepath.Join(p.paths.AttachmentsDir(p.home, threadID), stored.FileName)), nil
}
