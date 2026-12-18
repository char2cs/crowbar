package side

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/side/internal/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/side/internal/source"
)

const (
	MaxBytes     = 2 << 20
	rangeMarker  = ".."
	optionPrefix = "-"
	missingRef   = "ref is required"
	optionRef    = "ref must not start with a dash"
	missingPath  = "path is required"
	leavingPath  = "path leaves the repository"
	catFileOp    = "cat-file"
	sizeFlag     = "-s"
	blobKind     = "blob"
	specJoiner   = ":"
	decimalBase  = 10
	sizeBitWidth = 64
)

type Reader struct {
	git     source.Git
	working source.Working
}

func New(
	git source.Git,
	working source.Working,
) *Reader {
	return &Reader{git: git, working: working}
}

func (r *Reader) Read(
	dir string,
	ref string,
	path string,
	oldPath string,
) (
	texts source.Texts,
	err error,
) {
	if oldPath == "" {
		oldPath = path
	}
	if err = check(ref, path, oldPath); err != nil {
		return source.Texts{}, err
	}
	base, _, _ := strings.Cut(ref, rangeMarker)
	if texts.Old, err = r.revision(dir, base, oldPath); err != nil {
		return source.Texts{}, fmt.Errorf("side: old: %w", err)
	}
	if texts.New, err = r.newSide(dir, ref, path); err != nil {
		return source.Texts{}, fmt.Errorf("side: new: %w", err)
	}
	return texts, nil
}

func (r *Reader) newSide(
	dir string,
	ref string,
	path string,
) (
	side *string,
	err error,
) {
	_, head, ranged := strings.Cut(ref, rangeMarker)
	if ranged {
		return r.revision(dir, head, path)
	}
	text, present, err := r.working.Read(dir, path)
	if err != nil || !present {
		return nil, err
	}
	return &text, nil
}

func (r *Reader) revision(
	dir string,
	rev string,
	path string,
) (
	side *string,
	err error,
) {
	text, present, err := r.blob(dir, rev, path)
	if err != nil || !present {
		return nil, err
	}
	return &text, nil
}

func (r *Reader) blob(
	dir string,
	rev string,
	path string,
) (
	text string,
	present bool,
	err error,
) {
	spec := rev + specJoiner + path
	probe, err := r.git.Run(dir, catFileOp, sizeFlag, spec)
	if err != nil {
		return "", false, fmt.Errorf("probe blob size: %w", err)
	}
	if probe.ExitCode != 0 {
		return "", false, nil
	}
	size, err := strconv.ParseInt(strings.TrimSpace(probe.Stdout), decimalBase, sizeBitWidth)
	if err != nil {
		return "", false, fmt.Errorf("parse blob size %q: %w", probe.Stdout, err)
	}
	if size > MaxBytes {
		return "", false, fault.TooLargeError{Path: path}
	}
	blob, err := r.git.Run(dir, catFileOp, blobKind, spec)
	if err != nil {
		return "", false, fmt.Errorf("read blob %q: %w", spec, err)
	}
	if err = cli.RequireSuccess("side: read blob", blob); err != nil {
		return "", false, err
	}
	return blob.Stdout, true, nil
}

func check(
	ref string,
	paths ...string,
) error {
	if ref == "" {
		return fault.InvalidError{Reason: missingRef}
	}
	if strings.HasPrefix(ref, optionPrefix) {
		return fault.InvalidError{Reason: optionRef}
	}
	for _, path := range paths {
		if path == "" {
			return fault.InvalidError{Reason: missingPath}
		}
		if !filepath.IsLocal(filepath.FromSlash(path)) {
			return fault.InvalidError{Reason: leavingPath}
		}
	}
	return nil
}
