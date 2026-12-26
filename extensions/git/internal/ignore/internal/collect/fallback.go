package collect

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/match"
)

const (
	configFlag    = "-c"
	quotePathOff  = "core.quotePath=false"
	lsFilesOp     = "ls-files"
	othersFlag    = "--others"
	ignoredFlag   = "--ignored"
	standardFlag  = "--exclude-standard"
	directoryFlag = "--directory"
)

func Listed(
	runner Runner,
	root string,
) (
	patterns []string,
	err error,
) {
	out, err := runner.Run(root, configFlag, quotePathOff, lsFilesOp, othersFlag, ignoredFlag, standardFlag, directoryFlag)
	if err != nil {
		return nil, fmt.Errorf("ignore: ls-files %s: %w", root, err)
	}
	for line := range strings.SplitSeq(out, "\n") {
		line = strings.TrimRight(line, lineTrim)
		if line != "" {
			patterns = append(patterns, match.RootMark+line)
		}
	}
	return append(patterns, keepGit, keepGitInside), nil
}
