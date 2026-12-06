package scenario

import (
	"errors"
	"fmt"
)

var ErrNegativeCommits = errors.New("scenario: negative commit count")

type RepoFixture struct {
	Commits int  `yaml:"commits"`
	Origin  bool `yaml:"origin"`
}

func (r *RepoFixture) Validate() error {
	if r.Commits < 0 {
		return fmt.Errorf("validate repo commits %d: %w", r.Commits, ErrNegativeCommits)
	}
	return nil
}
