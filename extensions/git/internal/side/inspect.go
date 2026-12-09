package side

import (
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

const (
	diffOp          = "diff"
	noIndexFlag     = "--no-index"
	rawFlag         = "--raw"
	fullHashFlag    = "--no-abbrev"
	textFlag        = "--text"
	noPrefixFlag    = "--no-prefix"
	fullContext     = "-U2000000"
	pathsFollow     = "--"
	emptySide       = "/dev/null"
	absentPrefix    = "error: Could not access '"
	absentSuffix    = "'"
	directorySuffix = "/null'"
	modeField       = 1
	rawMinFields    = 2
	regularFile     = "100644"
	executableFile  = "100755"
	inspectFailed   = "side: inspect"
)

func inspect(
	git Git,
	dir string,
	path string,
) (
	present bool,
	err error,
) {
	out, err := git.Run(dir, diffOp, noIndexFlag, rawFlag, fullHashFlag, pathsFollow, emptySide, path)
	if err != nil {
		return false, fmt.Errorf("%s: %w", inspectFailed, err)
	}
	if out.Stdout == "" {
		return false, absence(out, path)
	}
	fields := strings.Fields(out.Stdout)
	if len(fields) < rawMinFields || !slices.Contains([]string{regularFile, executableFile}, fields[modeField]) {
		return false, NotRegularError{Path: path}
	}
	return true, nil
}

func absence(
	out cli.Result,
	path string,
) error {
	if strings.Contains(out.Stderr, absentPrefix+path+absentSuffix) {
		return nil
	}
	if strings.Contains(out.Stderr, absentPrefix+path+directorySuffix) {
		return NotRegularError{Path: path}
	}
	return &cli.GitError{Op: inspectFailed, ExitCode: out.ExitCode, Message: strings.TrimSpace(out.Stderr)}
}
