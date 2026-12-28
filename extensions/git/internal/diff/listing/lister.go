package listing

import (
	"errors"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/command"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/port"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/untracked"
)

const (
	pageFailed  = "diff: changed files"
	namesFailed = "diff: names of the changed files"
	oneFile     = 1
)

type Lister struct {
	git port.Streams
}

func New(git port.Streams) Lister {
	return Lister{git: git}
}

func (l Lister) Page(
	dir string,
	ref string,
	from scan.Position,
	limit int,
) (
	page scan.Page,
	err error,
) {
	if err = arg.CheckRef(ref); err != nil {
		return scan.Page{}, err
	}
	if from.Untracked {
		return untracked.Page(l.git, dir, from.Path, limit)
	}
	page, err = l.tracked(dir, ref, from.Path, limit)
	if err != nil {
		return scan.Page{}, err
	}
	if page.Next != nil || isRange(ref) {
		return page, nil
	}
	rest, err := untracked.Page(l.git, dir, "", limit-len(page.Files))
	if err != nil {
		return scan.Page{}, err
	}
	return page.With(rest), nil
}

func (l Lister) Window(
	dir string,
	ref string,
	offset int,
	limit int,
) (
	files []scan.ChangedFile,
	total int,
	err error,
) {
	var start scan.Position
	err = l.walk(dir, ref, func(found name) error {
		if total == offset {
			start = found.at
		}
		total++
		return nil
	})
	if err != nil || offset >= total {
		return nil, total, err
	}
	page, err := l.Page(dir, ref, start, limit)
	return page.Files, total, err
}

func (l Lister) File(
	dir string,
	ref string,
	path string,
) (
	file scan.ChangedFile,
	found bool,
	err error,
) {
	var at scan.Position
	err = l.walk(dir, ref, func(listed name) error {
		if !listed.is(path) {
			return nil
		}
		at, found = listed.at, true
		return output.ErrEnough
	})
	if err != nil || !found {
		return scan.ChangedFile{}, false, err
	}
	if at.Untracked {
		return untracked.File(l.git, dir, at.Path)
	}
	page, err := l.Page(dir, ref, at, oneFile)
	if err != nil || len(page.Files) == 0 {
		return scan.ChangedFile{}, false, err
	}
	return page.Files[0], true, nil
}

func (l Lister) tracked(
	dir string,
	ref string,
	from string,
	limit int,
) (
	page scan.Page,
	err error,
) {
	reading := scan.NewPage(limit)
	out, err := l.git.Stream(dir, reading, command.PatchFrom(from, ref)...)
	if err != nil {
		return scan.Page{}, fmt.Errorf("%s: %w", pageFailed, err)
	}
	if out.ExitCode == 0 {
		return reading.Page(), nil
	}
	if from == "" {
		return scan.Page{}, cli.RequireSuccess(pageFailed, out)
	}
	later, err := l.after(dir, ref, from)
	if err != nil || later == "" {
		return scan.Page{Files: []scan.ChangedFile{}}, err
	}
	return l.tracked(dir, ref, later, limit)
}

func (l Lister) after(
	dir string,
	ref string,
	gone string,
) (
	path string,
	err error,
) {
	err = l.changed(dir, ref, func(found name) error {
		if found.at.Path <= gone {
			return nil
		}
		path = found.at.Path
		return output.ErrEnough
	})
	return path, err
}

func (l Lister) walk(
	dir string,
	ref string,
	visit func(found name) error,
) error {
	enough := isRange(ref)
	err := l.changed(dir, ref, func(found name) error {
		stop := visit(found)
		enough = enough || errors.Is(stop, output.ErrEnough)
		return stop
	})
	if err != nil || enough {
		return err
	}
	return untracked.Names(l.git, dir, func(path string) error {
		return visit(name{at: scan.Position{Path: path, Untracked: true}})
	})
}

func (l Lister) changed(
	dir string,
	ref string,
	visit func(found name) error,
) error {
	if err := arg.CheckRef(ref); err != nil {
		return err
	}
	out, err := l.git.Stream(dir, newNames(visit), command.NamesAndStatus(ref)...)
	if err != nil {
		return fmt.Errorf("%s: %w", namesFailed, err)
	}
	return cli.RequireSuccess(namesFailed, out)
}

func isRange(ref string) bool {
	return strings.Contains(ref, command.RangeMarker)
}
