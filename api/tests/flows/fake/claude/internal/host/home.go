package host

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
	launchDir        = "fake-claude-launches"
	transcriptSuffix = ".jsonl"
	transcriptSeed   = "{}\n"
	DirectoryMode    = 0o750
	FileMode         = 0o600
)

var ErrUnsafeHome = errors.New("claude home is not inside the script's directory")

type Home struct {
	Dir string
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
	return Home{Dir: dir}, nil
}

func (h Home) TranscriptPath(
	cwd string,
	sessionID string,
) string {
	slug := strings.ReplaceAll(cwd, string(filepath.Separator), "-")
	return filepath.Join(h.Dir, projectsDir, slug, filepath.Base(sessionID)+transcriptSuffix)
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
	if err := os.MkdirAll(filepath.Clean(filepath.Dir(transcript)), DirectoryMode); err != nil {
		return fmt.Errorf("write session: %w", err)
	}
	if err := os.WriteFile(filepath.Clean(transcript), []byte(transcriptSeed), FileMode); err != nil {
		return fmt.Errorf("write session: %w", err)
	}
	return nil
}

func (h Home) RecordLaunch(
	sessionID string,
	args []string,
	cwd string,
	pid int,
) (
	err error,
) {
	file := filepath.Join(h.Dir, launchDir, filepath.Base(sessionID))
	if err = os.MkdirAll(filepath.Dir(file), DirectoryMode); err != nil {
		return fmt.Errorf("record launch: %w", err)
	}
	record, err := os.OpenFile(filepath.Clean(file), os.O_APPEND|os.O_CREATE|os.O_WRONLY, FileMode)
	if err != nil {
		return fmt.Errorf("record launch: %w", err)
	}
	defer func() { err = errors.Join(err, record.Close()) }()
	if _, err = fmt.Fprintf(record, "argv: %s\ncwd: %s\npid: %d\n", strings.Join(args, " "), cwd, pid); err != nil {
		return fmt.Errorf("record launch: %w", err)
	}
	return nil
}

func (h Home) Refuse(
	sessionID string,
) error {
	marker := h.refusal(sessionID)
	if err := os.MkdirAll(filepath.Clean(filepath.Dir(marker)), DirectoryMode); err != nil {
		return fmt.Errorf("refuse session: %w", err)
	}
	if err := os.WriteFile(filepath.Clean(marker), nil, FileMode); err != nil {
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
	return filepath.Join(h.Dir, refusedDir, filepath.Base(sessionID))
}
