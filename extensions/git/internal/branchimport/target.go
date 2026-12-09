package branchimport

import "github.com/char2cs/crowbar/extensions/git/internal/guest"

type target struct {
	call          guest.Call
	repo          string
	branch        string
	path          string
	key           string
	defaultBranch string
	roster        roster
}
