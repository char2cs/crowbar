package untracked

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/command"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/port"
)

const (
	binariesFailed  = "diff: new binary files"
	contentFlag     = "--eol"
	binaryContent   = " w/-text "
	pathSeparator   = "\t"
	recordSeparator = "\x00"
)

func binariesAmong(
	git port.Git,
	dir string,
	paths []string,
) (
	binaries map[string]struct{},
	err error,
) {
	binaries = map[string]struct{}{}
	for _, specs := range command.SpecGroups(paths) {
		args := []string{command.ListFilesOp, command.OthersFlag, command.NotIgnoredFlag, contentFlag, command.NulFlag, command.PathsFollow}
		out, runErr := git.Run(dir, append(args, specs...)...)
		if runErr != nil {
			return nil, fmt.Errorf("%s: %w", binariesFailed, runErr)
		}
		if err = cli.RequireSuccess(binariesFailed, out); err != nil {
			return nil, err
		}
		note(binaries, out.Stdout)
	}
	return binaries, nil
}

func note(
	binaries map[string]struct{},
	listed string,
) {
	for _, record := range cli.Records(listed, recordSeparator) {
		content, path, _ := strings.Cut(record, pathSeparator)
		if strings.Contains(content, binaryContent) {
			binaries[strings.Clone(path)] = struct{}{}
		}
	}
}
