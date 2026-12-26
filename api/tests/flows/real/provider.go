package real

import (
	"os"
	"path/filepath"
)

type Provider struct {
	Name  string
	Files []string
}

func Providers() []Provider {
	return []Provider{
		{Name: "claude", Files: []string{".claude/.credentials.json"}},
		{Name: "codex", Files: []string{".codex/auth.json"}},
		{Name: "hermes", Files: []string{".hermes/auth.json", ".hermes/.env"}},
	}
}

func (p Provider) present(
	home string,
) bool {
	for _, file := range p.Files {
		if holdsKey(filepath.Join(home, file)) {
			return true
		}
	}
	return false
}

func holdsKey(
	path string,
) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.Mode().IsRegular() && info.Size() > 0
}
