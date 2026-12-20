package fs

import (
	"fmt"
	"os"
	"path/filepath"

	corehome "github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"
)

const (
	sshDir      = ".ssh"
	gnupgDir    = ".gnupg"
	awsDir      = ".aws"
	configDir   = ".config"
	cliDir      = "gh"
	defaultFile = os.FileMode(0o644)
	defaultDir  = os.FileMode(0o755)
)

type Files interface {
	Read(scope tree.Scope, path string, offset int64, length int64) (data []byte, err error)
	List(scope tree.Scope, path string) (entries []tree.Entry, err error)
	Stat(scope tree.Scope, path string) (entry tree.Entry, err error)
	Write(scope tree.Scope, path string, data []byte) (err error)
	Mkdir(scope tree.Scope, path string) (err error)
	Remove(scope tree.Scope, path string, depth tree.Depth) (err error)
	Rename(scope tree.Scope, from string, to string) (err error)
}

func New(
	home string,
) (
	files Files,
	err error,
) {
	canonical, err := filepath.EvalSymlinks(home)
	if err != nil {
		return nil, fmt.Errorf("fs: resolve home: %w", err)
	}
	denied := []string{
		corehome.DefaultRootIn(canonical),
		filepath.Join(canonical, sshDir),
		filepath.Join(canonical, gnupgDir),
		filepath.Join(canonical, awsDir),
		filepath.Join(canonical, configDir, cliDir),
	}
	return &jail{home: canonical, denied: denied}, nil
}

type jail struct {
	home   string
	denied []string
}
