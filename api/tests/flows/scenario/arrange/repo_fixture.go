package arrange

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

var (
	ErrNegativeCommits = errors.New("scenario: negative commit count")
	ErrNegativeTree    = errors.New("scenario: negative folder or file count")
	ErrTreeNoCommits   = errors.New("scenario: a generated tree needs at least one commit")
	ErrChangedNoTree   = errors.New("scenario: changed files need a generated tree with that many files")
)

type RepoFixture struct {
	Name    string `yaml:"name"`
	Commits int    `yaml:"commits"`
	Origin  bool   `yaml:"origin"`
	Folders int    `yaml:"folders"`
	Files   int    `yaml:"files"`
	Changed int    `yaml:"changed"`
	Linked  bool   `yaml:"linked"`
}

func (r *RepoFixture) Validate() error {
	if r.Commits < 0 {
		return fmt.Errorf("validate repo commits %d: %w", r.Commits, ErrNegativeCommits)
	}
	negativeTree := r.Folders < 0 || r.Files < 0
	if negativeTree || r.Changed < 0 {
		return fmt.Errorf("validate repo tree %d/%d/%d: %w", r.Folders, r.Files, r.Changed, ErrNegativeTree)
	}
	if r.Commits == 0 && r.Folders+r.Files > 0 {
		return fmt.Errorf("validate repo tree: %w", ErrTreeNoCommits)
	}
	tooFewPlanted := r.Folders == 0 || r.Changed > r.Files
	if r.Changed > 0 && tooFewPlanted {
		return fmt.Errorf("validate repo tree %d changed: %w", r.Changed, ErrChangedNoTree)
	}
	if r.Name == "" {
		return nil
	}
	return kind.ValidateName("repo name", r.Name)
}
