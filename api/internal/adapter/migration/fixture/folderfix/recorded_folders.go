package folderfix

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/intake"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type RecordedFolders struct {
	Folders     map[string]folder.Folder
	Puts        []string
	Allocations map[string]string
	Icons       map[string][]byte
	Threads     map[domainthread.ID]intake.Minted
	FailAt      string
	FailOnce    bool
	FailMint    bool
}

func (r *RecordedFolders) Open(
	context.Context,
	home.Home,
) (
	folderplan.Session,
	error,
) {
	return r, nil
}

func (r *RecordedFolders) PutFolder(
	_ context.Context,
	write intake.Write,
) error {
	f := write.Folder
	if r.FailOnce && r.FailAt == f.ID {
		r.FailOnce = false
		return errFolderRefused
	}
	if write.Allocation != "" {
		r.Puts = append(r.Puts, "allocation:"+write.Allocation)
		r.Allocations[write.Allocation] = f.Space + "/" + f.Owner().String()
	}
	r.Puts = append(r.Puts, "folder:"+f.ID)
	r.Folders[f.ID] = f
	if len(write.Image) > 0 {
		r.Puts = append(r.Puts, "icon:"+f.ID)
		r.Icons[f.ID] = write.Image
	}
	return nil
}

func (r *RecordedFolders) MintThread(
	_ context.Context,
	thread intake.Minted,
) error {
	if r.FailMint {
		r.FailMint = false
		return errFolderRefused
	}
	r.Puts = append(r.Puts, "thread:"+thread.ID.String())
	r.Threads[thread.ID] = thread
	return nil
}

func (r *RecordedFolders) Close() error {
	return nil
}
