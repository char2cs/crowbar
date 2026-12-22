package migration

import (
	"github.com/char2cs/crowbar/api/tests/migration/legacy"
)

type corpusRepoSpec struct {
	Project    legacy.Project
	Name       string
	Path       string
	NodeParent string
	Label      string
	Color      string
	Emoji      string
	HasIcon    bool
	Deleting   bool
}
