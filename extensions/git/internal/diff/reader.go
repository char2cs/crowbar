package diff

import (
	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/commit"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/excerpt"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/hunk"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/port"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

type Reader interface {
	Actions(
		refs arg.Refs,
		sides port.Sides,
	) map[string]route.ActionFunc
	Page(
		dir string,
		ref string,
		from scan.Position,
		limit int,
	) (
		page scan.Page,
		err error,
	)
	Window(
		dir string,
		ref string,
		offset int,
		limit int,
	) (
		files []scan.ChangedFile,
		total int,
		err error,
	)
	File(
		dir string,
		ref string,
		path string,
	) (
		file scan.ChangedFile,
		found bool,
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
	Excerpt(
		dir string,
		ref string,
		path string,
		oldPath string,
		place excerpt.Place,
	) (
		lines excerpt.Excerpt,
		err error,
	)
}
