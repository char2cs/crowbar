package diff

import (
	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/commit"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/hunk"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/port"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

type Reader interface {
	Actions(
		refs arg.Refs,
		sides port.Sides,
	) map[string]route.ActionFunc
	Files(
		dir string,
		ref string,
	) (
		files []summary.Summary,
		err error,
	)
	RangeFiles(
		dir string,
		ref string,
	) (
		files []summary.Summary,
		err error,
	)
	Head(dir string) (
		head string,
		ok bool,
	)
	Outline(
		dir string,
		ref string,
	) (
		files []scan.FileOutline,
		err error,
	)
	RangeOutline(
		dir string,
		ref string,
	) (
		files []scan.FileOutline,
		err error,
	)
	Log(
		dir string,
		limit int,
		skip int,
	) (
		commits []commit.Commit,
		err error,
	)
	Patch(
		dir string,
		ref string,
		path string,
		oldPath string,
		span hunk.Span,
	) (
		patch hunk.Patch,
		err error,
	)
}
