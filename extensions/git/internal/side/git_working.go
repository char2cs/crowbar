package side

import (
	"fmt"
	"strings"
)

const (
	hunkMarker      = "\n@@ "
	lineBreak       = "\n"
	addedMarker     = "+"
	unterminated    = "\\"
	maxDiffExitCode = 1
)

type GitWorking struct {
	git Git
}

func NewGitWorking(git Git) *GitWorking {
	return &GitWorking{git: git}
}

func (w *GitWorking) Read(
	dir string,
	path string,
) (
	text string,
	present bool,
	err error,
) {
	present, err = inspect(w.git, dir, path)
	if err != nil || !present {
		return "", false, err
	}
	out, err := w.git.Run(dir, diffOp, noIndexFlag, textFlag, noPrefixFlag, fullContext, pathsFollow, emptySide, path)
	if err != nil {
		return "", false, fmt.Errorf("side: read %s: %w", path, err)
	}
	if out.ExitCode > maxDiffExitCode {
		return "", false, fmt.Errorf("side: read %s: exit %d: %s", path, out.ExitCode, strings.TrimSpace(out.Stderr))
	}
	text = addedText(out.Stdout)
	if len(text) > MaxBytes {
		return "", false, TooLargeError{Path: path}
	}
	return text, true, nil
}

func addedText(diff string) string {
	_, body, found := strings.Cut(diff, hunkMarker)
	if !found {
		return ""
	}
	_, body, _ = strings.Cut(body, lineBreak)
	var text strings.Builder
	cut := false
	for line := range strings.SplitSeq(body, lineBreak) {
		switch {
		case strings.HasPrefix(line, addedMarker):
			text.WriteString(line[len(addedMarker):])
			text.WriteString(lineBreak)
		case strings.HasPrefix(line, unterminated):
			cut = true
		}
	}
	if cut {
		return strings.TrimSuffix(text.String(), lineBreak)
	}
	return text.String()
}
