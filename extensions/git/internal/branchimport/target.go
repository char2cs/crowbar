package branchimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type target struct {
	call          invocation.Call
	repo          string
	branch        string
	path          string
	key           string
	defaultBranch string
	roster        roster
}
