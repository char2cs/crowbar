package source

import (
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/side/fault"
)

const (
	DiffOp          = "diff"
	NoIndexFlag     = "--no-index"
	rawFlag         = "--raw"
	fullHashFlag    = "--no-abbrev"
	TextFlag        = "--text"
	NoTextconvFlag  = "--no-textconv"
	NoPrefixFlag    = "--no-prefix"
	FullContext     = "-U2000000"
	PathsFollow     = "--"
	EmptySide       = "/dev/null"
	absentPrefix    = "error: Could not access '"
	absentSuffix    = "'"
	directorySuffix = "/null'"
	modeField       = 1
	rawMinFields    = 2
	regularFile     = "100644"
	executableFile  = "100755"
	inspectFailed   = "side: inspect"
)

func Inspect(
	git Git,
	dir string,
	path string,
) (
	present bool,
	err error,
) {
	out, err := git.Run(dir, DiffOp, NoIndexFlag, rawFlag, fullHashFlag, PathsFollow, EmptySide, path)
	if err != nil {
		return false, fmt.Errorf("%s: %w", inspectFailed, err)
	}
	if out.Stdout == "" {
		return false, absence(out, path)
	}
	fields := strings.Fields(out.Stdout)
	if len(fields) < rawMinFields || !slices.Contains([]string{regularFile, executableFile}, fields[modeField]) {
		return false, fault.NotRegularError{Path: path}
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
		return fault.NotRegularError{Path: path}
	}
	return &cli.GitError{Op: inspectFailed, ExitCode: out.ExitCode, Message: strings.TrimSpace(out.Stderr)}
}
