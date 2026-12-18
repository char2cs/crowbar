package arrange

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

var ErrNegativeCommits = errors.New("scenario: negative commit count")

type RepoFixture struct {
	Name    string `yaml:"name"`
	Commits int    `yaml:"commits"`
	Origin  bool   `yaml:"origin"`
}

func (r *RepoFixture) Validate() error {
	if r.Commits < 0 {
		return fmt.Errorf("validate repo commits %d: %w", r.Commits, ErrNegativeCommits)
	}
	if r.Name == "" {
		return nil
	}
	return kind.ValidateName("repo name", r.Name)
}
