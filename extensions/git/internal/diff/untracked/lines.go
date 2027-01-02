package untracked

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/command"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/port"
)

const (
	linesFailed   = "diff: lines of new files"
	nothingFound  = 1
	lineSeparator = "\n"
)

func linesIn(
	git port.Git,
	dir string,
	paths []string,
) (
	lines map[string]int,
	err error,
) {
	lines = map[string]int{}
	for _, specs := range command.SpecGroups(paths) {
		out, runErr := git.Run(dir, command.LinesOfNew(specs)...)
		if runErr != nil {
			return nil, fmt.Errorf("%s: %w", linesFailed, runErr)
		}
		if out.ExitCode > nothingFound {
			return nil, cli.RequireSuccess(linesFailed, out)
		}
		if err = count(lines, out.Stdout); err != nil {
			return nil, err
		}
	}
	return lines, nil
}

func count(
	lines map[string]int,
	found string,
) error {
	for found != "" {
		path, rest, _ := strings.Cut(found, recordSeparator)
		number, next, _ := strings.Cut(rest, lineSeparator)
		counted, err := strconv.Atoi(number)
		if err != nil {
			return fmt.Errorf("%s: %w", linesFailed, err)
		}
		lines[strings.Clone(path)] = counted
		found = next
	}
	return nil
}
