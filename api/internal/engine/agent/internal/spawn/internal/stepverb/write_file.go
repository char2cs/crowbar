package stepverb

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/runstep"
)

const (
	fileKeyPath    = "path"
	fileKeyFrom    = "from"
	fileKeyContent = "content"
	homePrefix     = "~/"
	scratchDirMode = 0o700
	scratchFileMod = 0o600
)

func writeFile(
	args runstep.StepArgs,
	_ *spawn.Plan,
) error {
	path := args.String(fileKeyPath)
	if err := os.MkdirAll(filepath.Dir(path), scratchDirMode); err != nil {
		return fmt.Errorf("agents: write_file mkdir: %w", err)
	}
	from := args.String(fileKeyFrom)
	if from == "" {
		return os.WriteFile(path, []byte(args.String(fileKeyContent)), scratchFileMod)
	}
	source := expandHome(from)
	if _, err := os.Stat(source); err != nil {
		return os.WriteFile(path, nil, scratchFileMod)
	}
	return copyFile(source, path)
}

func expandHome(
	path string,
) string {
	if !strings.HasPrefix(path, homePrefix) {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return filepath.Join(home, path[len(homePrefix):])
}

func copyFile(
	source string,
	destination string,
) (
	err error,
) {
	in, err := os.Open(filepath.Clean(source))
	if err != nil {
		return fmt.Errorf("agents: copy open: %w", err)
	}
	defer func() { err = closeAfter(err, in) }()

	out, err := os.OpenFile(filepath.Clean(destination), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, scratchFileMod)
	if err != nil {
		return fmt.Errorf("agents: copy create: %w", err)
	}
	defer func() { err = closeAfter(err, out) }()

	if _, err := io.Copy(out, in); err != nil {
		return fmt.Errorf("agents: copy: %w", err)
	}
	return nil
}

func closeAfter(
	primary error,
	closer io.Closer,
) error {
	closeErr := closer.Close()
	if primary != nil {
		return primary
	}
	if closeErr != nil {
		return fmt.Errorf("agents: close: %w", closeErr)
	}
	return nil
}
