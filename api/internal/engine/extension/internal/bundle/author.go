package bundle

import (
	"errors"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func (s *Server) Author(
	id domain.ExtensionID,
) (
	author string,
	err error,
) {
	version, err := s.versions.Current(id)
	if errors.Is(err, fault.ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(filepath.Join(s.versions.versionDir(id, version), manifestName))
	if err != nil {
		return "", err
	}
	var parsed manifestAuthor
	if err = yaml.Unmarshal(data, &parsed); err != nil {
		return "", fault.Invalid{Reason: err.Error()}
	}
	return parsed.Author, nil
}
