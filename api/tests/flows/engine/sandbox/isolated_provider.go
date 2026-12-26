package sandbox

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	EnvClaudeConfig = "CLAUDE_CONFIG_DIR"

	providerDirName  = "provider"
	claudeConfigName = "claude-home"
	scriptFileMode   = 0o600
)

type IsolatedProvider struct {
	Script       string
	ClaudeConfig string
}

func IsolateProvider(
	parent string,
	script string,
) (
	isolated IsolatedProvider,
	err error,
) {
	dir := filepath.Join(parent, providerDirName)
	isolated = IsolatedProvider{
		Script:       filepath.Join(dir, filepath.Base(script)),
		ClaudeConfig: filepath.Join(dir, claudeConfigName),
	}
	if err = os.MkdirAll(isolated.ClaudeConfig, DirMode); err != nil {
		return IsolatedProvider{}, fmt.Errorf("isolate provider: create %s: %w", isolated.ClaudeConfig, err)
	}
	data, err := os.ReadFile(filepath.Clean(script))
	if err != nil {
		return IsolatedProvider{}, fmt.Errorf("isolate provider: read script: %w", err)
	}
	if err = writeScript(dir, filepath.Base(script), data); err != nil {
		return IsolatedProvider{}, err
	}
	return isolated, nil
}

func writeScript(
	dir string,
	name string,
	data []byte,
) (
	err error,
) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("isolate provider: open %s: %w", dir, err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	if err = root.WriteFile(name, data, scriptFileMode); err != nil {
		return fmt.Errorf("isolate provider: write script: %w", err)
	}
	return nil
}
