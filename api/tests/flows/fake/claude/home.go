package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	envClaudeHome    = "CLAUDE_CONFIG_DIR"
	projectsDir      = "projects"
	refusedDir       = "fake-claude-refused"
	transcriptSuffix = ".jsonl"
	transcriptSeed   = "{}\n"
	directoryMode    = 0o750
	fileMode         = 0o600
)

var ErrUnsafeHome = errors.New("claude home is not inside the script's directory")

type Home struct {
	dir string
}

func OpenHome(
	lookup func(string) (string, bool),
	scriptPath string,
) (
	home Home,
	err error,
) {
	named, set := lookup(envClaudeHome)
	if !set || named == "" {
		return Home{}, fmt.Errorf("open home: %s is unset: %w", envClaudeHome, ErrUnsafeHome)
	}
	dir, err := filepath.EvalSymlinks(named)
	if err != nil {
		return Home{}, fmt.Errorf("open home: resolve %s: %w", envClaudeHome, err)
	}
	root, err := filepath.EvalSymlinks(filepath.Dir(scriptPath))
	if err != nil {
		return Home{}, fmt.Errorf("open home: resolve script directory: %w", err)
	}
	relative, err := filepath.Rel(root, dir)
	outside := relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator))
	if err != nil || outside {
		return Home{}, fmt.Errorf("open home: %s: %w", dir, ErrUnsafeHome)
	}
	return Home{dir: dir}, nil
}

func (h Home) TranscriptPath(
	cwd string,
	sessionID string,
) string {
	slug := strings.ReplaceAll(cwd, string(filepath.Separator), "-")
	return filepath.Join(h.dir, projectsDir, slug, filepath.Base(sessionID)+transcriptSuffix)
}

func (h Home) Resumable(
	cwd string,
	sessionID string,
) bool {
	return !h.Refused(sessionID) && h.HasSession(cwd, sessionID)
}

func (h Home) HasSession(
	cwd string,
	sessionID string,
) bool {
	_, err := os.Stat(h.TranscriptPath(cwd, sessionID))
	return err == nil
}

func (h Home) WriteSession(
	cwd string,
	sessionID string,
) error {
	transcript := h.TranscriptPath(cwd, sessionID)
	if err := os.MkdirAll(filepath.Clean(filepath.Dir(transcript)), directoryMode); err != nil {
		return fmt.Errorf("write session: %w", err)
	}
	if err := os.WriteFile(filepath.Clean(transcript), []byte(transcriptSeed), fileMode); err != nil {
		return fmt.Errorf("write session: %w", err)
	}
	return nil
}

func (h Home) Refuse(
	sessionID string,
) error {
	marker := h.refusal(sessionID)
	if err := os.MkdirAll(filepath.Clean(filepath.Dir(marker)), directoryMode); err != nil {
		return fmt.Errorf("refuse session: %w", err)
	}
	if err := os.WriteFile(filepath.Clean(marker), nil, fileMode); err != nil {
		return fmt.Errorf("refuse session: %w", err)
	}
	return nil
}

func (h Home) Refused(
	sessionID string,
) bool {
	_, err := os.Stat(h.refusal(sessionID))
	return err == nil
}

func (h Home) refusal(
	sessionID string,
) string {
	return filepath.Join(h.dir, refusedDir, filepath.Base(sessionID))
}
