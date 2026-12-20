package scope

import (
	"fmt"

	filescope "github.com/char2cs/crowbar/extensions/git/internal/tool/filescope"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
	domainowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	notCheckout = "review scope: %s is not a checkout"
	baseFailed  = "review scope: base: %w"
	filesFailed = "review scope: files: %w"
	outlineFail = "review scope: outline: %w"
)

type Adapter struct {
	Diff Diff
	Refs arg.Refs
}

func (s Adapter) Scope(owner string) (
	scope filescope.Scope,
	err error,
) {
	dir, err := checkoutOf(owner)
	if err != nil {
		return filescope.Scope{}, err
	}
	base, err := s.Refs.Base(invocation.Call{FolderKey: owner, OwnedFolder: owner, CWD: dir})
	if err != nil {
		return filescope.Scope{}, fmt.Errorf(baseFailed, err)
	}
	files, err := s.Diff.Files(dir, base)
	if err != nil {
		return filescope.Scope{}, fmt.Errorf(filesFailed, err)
	}
	outline, err := s.Diff.Outline(dir, base)
	if err != nil {
		return filescope.Scope{}, fmt.Errorf(outlineFail, err)
	}
	return filescope.Scope{Base: base, Files: scopeFiles(files), Outline: scopeOutline(outline)}, nil
}

func checkoutOf(owner string) (
	dir string,
	err error,
) {
	parsed, found := domainowner.ParseKey(owner)
	switch {
	case found && parsed.Kind == domainowner.KindWorktree:
		return parsed.Path, nil
	case found && parsed.Kind == domainowner.KindRepo:
		return parsed.Root, nil
	}
	return "", problem.Invalid(fmt.Sprintf(notCheckout, owner))
}

func scopeFiles(files []summary.Summary) (
	out []filescope.ScopeFile,
) {
	out = make([]filescope.ScopeFile, 0, len(files))
	for _, file := range files {
		out = append(out, filescope.ScopeFile{
			Path:      file.Path,
			OldPath:   file.OldPath,
			Status:    string(file.Status),
			Additions: file.Additions,
			Deletions: file.Deletions,
		})
	}
	return out
}

func scopeOutline(files []scan.FileOutline) (
	out []filescope.FileOutline,
) {
	out = make([]filescope.FileOutline, 0, len(files))
	for _, file := range files {
		hunks := make([]filescope.Hunk, 0, len(file.Hunks))
		for _, hunk := range file.Hunks {
			hunks = append(hunks, filescope.Hunk(hunk))
		}
		out = append(out, filescope.FileOutline{
			Path:      file.Path,
			OldPath:   file.OldPath,
			Hunks:     hunks,
			IsPartial: file.IsPartial,
		})
	}
	return out
}
