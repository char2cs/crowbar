package fs

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	crowbarDir  = ".crowbar"
	sshDir      = ".ssh"
	gnupgDir    = ".gnupg"
	awsDir      = ".aws"
	configDir   = ".config"
	cliDir      = "gh"
	defaultFile = os.FileMode(0o644)
	defaultDir  = os.FileMode(0o755)
)

type Files struct {
	home   string
	denied []string
}

func New(
	home string,
) (
	files *Files,
	err error,
) {
	canonical, err := filepath.EvalSymlinks(home)
	if err != nil {
		return nil, fmt.Errorf("fs: resolve home: %w", err)
	}
	denied := []string{
		filepath.Join(canonical, crowbarDir),
		filepath.Join(canonical, sshDir),
		filepath.Join(canonical, gnupgDir),
		filepath.Join(canonical, awsDir),
		filepath.Join(canonical, configDir, cliDir),
	}
	return &Files{home: canonical, denied: denied}, nil
}
