package scope

import (
	"fmt"

	filescope "github.com/char2cs/crowbar/extensions/git/internal/tool/filescope"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	domainowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	notCheckout   = "review scope: %s is not a checkout"
	foldersFailed = "review scope: folders: %w"
	baseFailed    = "review scope: base: %w"
	filesFailed   = "review scope: files: %w"
)

type Adapter struct {
	Diff    Diff
	Refs    arg.Refs
	Folders Folders
}

func (s Adapter) Scope(
	space string,
	owner string,
	offset int,
	limit int,
) (
	scope filescope.Scope,
	err error,
) {
	dir, base, err := s.placeOf(space, owner)
	if err != nil {
		return filescope.Scope{}, err
	}
	files, total, err := s.Diff.Window(dir, base, offset, limit)
	if err != nil {
		return filescope.Scope{}, fmt.Errorf(filesFailed, err)
	}
	return filescope.Scope{Base: base, Files: scopeFiles(files), Outline: scopeOutline(files), Total: total}, nil
}

func (s Adapter) Outline(
	space string,
	owner string,
	path string,
) (
	file filescope.FileOutline,
	found bool,
	err error,
) {
	dir, base, err := s.placeOf(space, owner)
	if err != nil {
		return filescope.FileOutline{}, false, err
	}
	changed, found, err := s.Diff.File(dir, base, path)
	if err != nil {
		return filescope.FileOutline{}, false, fmt.Errorf(filesFailed, err)
	}
	if !found || changed.Status == scan.StatusUntracked {
		return filescope.FileOutline{}, false, nil
	}
	return outlineOf(changed), true, nil
}

func (s Adapter) placeOf(
	space string,
	owner string,
) (
	dir string,
	base string,
	err error,
) {
	dir, err = s.checkoutOf(space, owner)
	if err != nil {
		return "", "", err
	}
	base, err = s.Refs.Base(invocation.Call{FolderKey: owner, OwnedFolder: owner, CWD: dir})
	if err != nil {
		return "", "", fmt.Errorf(baseFailed, err)
	}
	return dir, base, nil
}

func (s Adapter) checkoutOf(
	space string,
	owner string,
) (
	dir string,
	err error,
) {
	path, err := s.pathOf(space, owner)
	if err != nil {
		return "", err
	}
	parsed, found := domainowner.ParsePlaced(owner, path)
	switch {
	case found && parsed.Kind == domainowner.KindWorktree:
		return parsed.Path, nil
	case found && parsed.Kind == domainowner.KindRepo:
		return parsed.Root, nil
	}
	return "", problem.Invalid(fmt.Sprintf(notCheckout, owner))
}

func (s Adapter) pathOf(
	space string,
	owner string,
) (
	path string,
	err error,
) {
	listed, err := s.Folders.List(space)
	if err != nil {
		return "", fmt.Errorf(foldersFailed, err)
	}
	for _, folder := range listed {
		if folder.Spec.Key == owner && folder.Spec.Path != nil {
			return *folder.Spec.Path, nil
		}
	}
	return "", nil
}

func scopeFiles(files []scan.ChangedFile) (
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

func scopeOutline(files []scan.ChangedFile) (
	out []filescope.FileOutline,
) {
	out = make([]filescope.FileOutline, 0, len(files))
	for _, file := range files {
		out = append(out, outlineOf(file))
	}
	return out
}

func outlineOf(file scan.ChangedFile) filescope.FileOutline {
	hunks := make([]filescope.Hunk, 0, len(file.Hunks))
	for _, hunk := range file.Hunks {
		hunks = append(hunks, filescope.Hunk(hunk))
	}
	return filescope.FileOutline{Path: file.Path, OldPath: file.OldPath, Hunks: hunks, IsPartial: file.IsPartial}
}
