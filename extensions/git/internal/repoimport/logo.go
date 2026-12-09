package repoimport

import (
	"fmt"
	"path/filepath"
)

func logoCandidates() []string {
	return []string{
		"favicon.svg",
		"favicon.ico",
		"favicon.png",
		"logo.svg",
		"logo.png",
		"public/logo.svg",
		"public/logo.png",
		"public/favicon.svg",
		"public/favicon.ico",
		"public/favicon.png",
		"src/assets/logo.svg",
		"src/assets/logo.png",
	}
}

func (s *Service) logo(repo string) (
	image []byte,
	err error,
) {
	for _, relative := range logoCandidates() {
		path := filepath.Join(repo, relative)
		found, statErr := s.deps.Files.Stat(path)
		if statErr != nil {
			return nil, fmt.Errorf("repoimport: stat %s: %w", path, statErr)
		}
		if found {
			return s.deps.Files.Read(path)
		}
	}
	return nil, nil
}
