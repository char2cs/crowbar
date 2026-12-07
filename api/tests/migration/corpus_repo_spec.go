package migration

import "github.com/char2cs/crowbar/api/internal/domain"

type corpusRepoSpec struct {
	Project    domain.Project
	Name       string
	Path       string
	NodeParent string
	Label      string
	Color      string
	Emoji      string
	HasIcon    bool
	Deleting   bool
}
