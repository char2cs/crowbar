package site

import (
	domainowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
)

const reasonNotGitFolder = "not a git folder: "

func CallFolder(call invocation.Call) (
	target Folder,
	err error,
) {
	owner, owned := domainowner.ParseKey(call.FolderKey)
	if !owned {
		return Folder{}, problem.Invalid(reasonNotGitFolder + call.FolderKey)
	}
	return Folder{ID: call.FolderID, Owner: call.FolderKey, Kind: scope.Kind(owner.Kind)}, nil
}
