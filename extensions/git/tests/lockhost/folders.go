package lockhost

import (
	folderrecord "github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
)

const (
	OwnerKey = "owner-1"
	FolderID = "folder-1"
)

const (
	WorktreeKey   = "repo:/work/app/wt:/work/app-wt"
	RepoFolderKey = "repo:/work/app"
	BranchFolder  = "repo:/work/app/branch:feature"
)

type placedRows struct{}

func (placedRows) List(string) (
	listed []store.Entry,
	err error,
) {
	path := "/work/app-wt"
	worktree := folderrecord.Spec{Key: "repo:/work/app/wt:/work/app-wt", Path: &path}
	held := folderrecord.Spec{Key: "repo:/work/app/branch:feature"}
	return []store.Entry{{Spec: worktree}, {Spec: held}}, nil
}

func Worktree() site.Folder {
	return site.Folder{ID: FolderID, Owner: OwnerKey, Kind: scope.KindWorktree}
}

func Protect(service lock.Service) error {
	return service.SyncProtected(Worktree())
}

func Unlock(service lock.Service) error {
	return service.Unlock(Worktree())
}

func OfKind(kind scope.Kind) site.Folder {
	return site.Folder{ID: FolderID, Owner: OwnerKey, Kind: kind}
}

func (placedRows) Offer(
	string,
	store.Entry,
) {
}
