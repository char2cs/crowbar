package reading

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/model/folderargument"
	"github.com/char2cs/crowbar/api/internal/app/model/folderview"
	"github.com/char2cs/crowbar/api/internal/app/model/spaceview"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type readService struct {
	reads Reads
	icons Icons
}

func (s *readService) Tree(
	ctx context.Context,
	space string,
) (
	snapshot Snapshot,
	err error,
) {
	if space == "" {
		return Snapshot{}, folderargument.ErrSpaceRequired
	}
	read, err := s.reads.Tree(ctx, space)
	if err != nil {
		return Snapshot{}, fmt.Errorf("folder: tree %s: %w", space, err)
	}
	return snapshotOf(read), nil
}

func (s *readService) ShownFolder(
	ctx context.Context,
	space string,
	id string,
) (
	view folderview.View,
	found bool,
	err error,
) {
	if err = folderargument.RequireSpaceAndID(space, id); err != nil {
		return folderview.View{}, false, err
	}
	shown, found, err := s.reads.ShownFolder(ctx, space, id)
	if err != nil {
		return folderview.View{}, false, fmt.Errorf("folder: read %s: %w", id, err)
	}
	if !found {
		return folderview.View{}, false, nil
	}
	return folderview.ViewOf(shown.Folder, factsOf(shown)), true, nil
}

func (s *readService) ShownThread(
	ctx context.Context,
	space string,
	id string,
) (
	view folderview.ThreadView,
	found bool,
	err error,
) {
	if err = folderargument.RequireSpaceAndID(space, id); err != nil {
		return folderview.ThreadView{}, false, err
	}
	shown, found, err := s.reads.ShownThread(ctx, space, id)
	if err != nil {
		return folderview.ThreadView{}, false, fmt.Errorf("folder: read thread %s: %w", id, err)
	}
	if !found {
		return folderview.ThreadView{}, false, nil
	}
	return folderview.ThreadViewOf(shown.ID, shown.Placement), true, nil
}

func factsOf(
	shown structure.ReadFolder,
) folderview.Facts {
	return folderview.Facts{
		ParentThread: shown.ParentThread.String(),
		Enabled:      shown.OwnerEnabled,
		WriteDeny:    folderview.WriteDenyView{Denied: shown.FileWrite.Denied, Reason: shown.FileWrite.Reason},
	}
}

func (s *readService) Icon(
	ctx context.Context,
	space string,
	id string,
) (
	image []byte,
	err error,
) {
	if err = folderargument.RequireSpaceAndID(space, id); err != nil {
		return nil, err
	}
	image, err = s.icons.Icon(ctx, space, id)
	if err != nil {
		return nil, fmt.Errorf("folder: icon %s: %w", id, err)
	}
	return image, nil
}

func snapshotOf(
	read structure.ReadSnapshot,
) Snapshot {
	sources := make([]domainfolder.Folder, 0, len(read.Folders))
	facts := make(map[string]folderview.Facts, len(read.Folders))
	for _, shown := range read.Folders {
		sources = append(sources, shown.Folder)
		facts[shown.ID] = factsOf(shown)
	}
	return Snapshot{
		Rev:     read.Rev,
		Offsets: read.Offsets,
		Tree: spaceview.Tree{
			Space:   read.Space,
			Folders: folderview.ViewsOf(sources, facts),
			Threads: threadViews(read.Threads),
		},
	}
}

func threadViews(
	read []structure.ReadThread,
) (
	views []folderview.ThreadView,
) {
	views = make([]folderview.ThreadView, 0, len(read))
	for _, shown := range read {
		views = append(views, folderview.ThreadViewOf(shown.ID, shown.Placement))
	}
	slices.SortFunc(views, compareThreadViews)
	return views
}

func compareThreadViews(
	a folderview.ThreadView,
	b folderview.ThreadView,
) int {
	return cmp.Or(cmp.Compare(a.Order, b.Order), cmp.Compare(a.Thread, b.Thread))
}

func New(
	reads Reads,
	icons Icons,
) Reader {
	return &readService{reads: reads, icons: icons}
}
