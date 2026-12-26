package untracked

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/port"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

const (
	binariesFailed  = "diff: new binary files"
	contentFlag     = "--eol"
	binaryContent   = " w/-text "
	pathSeparator   = "\t"
	recordSeparator = "\x00"
)

func Binaries(
	git port.Git,
	dir string,
) (
	files []scan.FileOutline,
	err error,
) {
	out, err := git.Run(dir, arg.ListFilesOp, arg.OthersFlag, arg.NotIgnoredFlag, contentFlag, arg.NulFlag)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", binariesFailed, err)
	}
	if err = cli.RequireSuccess(binariesFailed, out); err != nil {
		return nil, err
	}
	for _, record := range strings.Split(out.Stdout, recordSeparator) {
		content, path, found := strings.Cut(record, pathSeparator)
		if !found || !strings.Contains(content, binaryContent) {
			continue
		}
		files = append(files, scan.FileOutline{Path: path, Hunks: []scan.HunkShape{}, IsBinary: true})
	}
	return files, nil
}
