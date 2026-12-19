package setup

import (
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/emblem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/port"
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

func LogoSource(files port.Files) emblem.ImageSource {
	return func(repo string) (
		image []byte,
		err error,
	) {
		return logoOf(files, repo)
	}
}

func logoOf(
	files port.Files,
	repo string,
) (
	image []byte,
	err error,
) {
	for _, relative := range logoCandidates() {
		path := filepath.Join(repo, relative)
		found, statErr := files.Stat(path)
		if statErr != nil {
			return nil, fmt.Errorf("repoimport: stat %s: %w", path, statErr)
		}
		if found {
			return files.Read(path)
		}
	}
	return nil, nil
}
