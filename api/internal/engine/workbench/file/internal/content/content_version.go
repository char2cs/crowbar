package content

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/safepath"
)

var ErrDocumentChanged = problem.New(problem.Conflict, "the file changed since it was read")

func VersionOf(
	content string,
	encoding string,
) (
	string,
	error,
) {
	data, err := decodeContent(content, encoding)
	if err != nil {
		return "", fmt.Errorf("content: version: %w", err)
	}
	return versionOf(data), nil
}

func versionOf(
	data []byte,
) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func Unchanged(
	repoPath string,
	filePath string,
	base string,
) error {
	full, err := safepath.Resolve(repoPath, filePath)
	if err != nil {
		return fmt.Errorf("content: compare %s: %w", filePath, err)
	}
	return unchangedAt(full, base)
}

func UnchangedAbs(
	abs string,
	base string,
) error {
	if err := requireAbs(abs); err != nil {
		return fmt.Errorf("content: compare %s: %w", abs, err)
	}
	return unchangedAt(abs, base)
}

func unchangedAt(
	full string,
	base string,
) error {
	data, err := readCapped(full)
	if errors.Is(err, fs.ErrNotExist) {
		return ErrDocumentChanged
	}
	if err != nil {
		return fmt.Errorf("content: compare: %w", err)
	}
	if versionOf(data) != base {
		return ErrDocumentChanged
	}
	return nil
}
