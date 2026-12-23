package host

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	envClaudeHome    = "CLAUDE_CONFIG_DIR"
	projectsDir      = "projects"
	refusedDir       = "fake-claude-refused"
	launchDir        = "fake-claude-launches"
	inputDir         = "fake-claude-inputs"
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

func (h Home) SessionPath(
	cwd string,
	sessionID string,
) string {
	own := h.TranscriptPath(cwd, sessionID)
	if _, err := os.Stat(own); err == nil {
		return own
	}
	others, err := filepath.Glob(filepath.Join(h.Dir, projectsDir, "*", filepath.Base(own)))
	if err != nil || len(others) != 1 {
		return own
	}
	return others[0]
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
	_, err := os.Stat(h.SessionPath(cwd, sessionID))
	return err == nil
}

func (h Home) WriteSession(
	cwd string,
	sessionID string,
) error {
	transcript := h.SessionPath(cwd, sessionID)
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
	at time.Time,
) error {
	entry := fmt.Sprintf("argv: %s\ncwd: %s\npid: %d\nat: %d\n", strings.Join(args, " "), cwd, pid, at.UnixNano())
	if err := h.record(launchDir, sessionID, entry); err != nil {
		return fmt.Errorf("record launch: %w", err)
	}
	return nil
}

func (h Home) RecordReady(
	sessionID string,
	at time.Time,
) error {
	if err := h.record(launchDir, sessionID, fmt.Sprintf("ready: %d\n", at.UnixNano())); err != nil {
		return fmt.Errorf("record ready: %w", err)
	}
	return nil
}

func (h Home) RecordInput(
	sessionID string,
	line string,
	at time.Time,
) error {
	entry := fmt.Sprintf("line: %s\nat: %d\n", line, at.UnixNano())
	if err := h.record(inputDir, sessionID, entry); err != nil {
		return fmt.Errorf("record input: %w", err)
	}
	return nil
}

func (h Home) record(
	kind string,
	sessionID string,
	entry string,
) (
	err error,
) {
	file := filepath.Join(h.Dir, kind, filepath.Base(sessionID))
	if err = os.MkdirAll(filepath.Dir(file), DirectoryMode); err != nil {
		return err
	}
	record, err := os.OpenFile(filepath.Clean(file), os.O_APPEND|os.O_CREATE|os.O_WRONLY, FileMode)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, record.Close()) }()
	_, err = record.WriteString(entry)
	return err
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
