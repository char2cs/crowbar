package untracked

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/command"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/port"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

const (
	fileFailed  = "diff: new file"
	oneFile     = 1
	differsExit = 1
)

func File(
	git port.Streams,
	dir string,
	path string,
) (
	file scan.ChangedFile,
	found bool,
	err error,
) {
	reading := scan.NewPage(oneFile)
	out, err := git.Stream(dir, reading, command.PatchOfNew(path)...)
	if err != nil {
		return scan.ChangedFile{}, false, fmt.Errorf("%s: %w", fileFailed, err)
	}
	if out.ExitCode > differsExit {
		return scan.ChangedFile{}, false, cli.RequireSuccess(fileFailed, out)
	}
	files := reading.Page().Files
	if len(files) == 0 {
		return scan.ChangedFile{}, false, nil
	}
	file = files[0]
	file.Path, file.Status = path, scan.StatusUntracked
	return file, true, nil
}
