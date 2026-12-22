package newthread

import (
	"context"
	"fmt"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Place struct {
	folders PlaceFolders
	threads PlaceThreads
}

func NewPlace(
	folders PlaceFolders,
	threads PlaceThreads,
) *Place {
	return &Place{folders: folders, threads: threads}
}

func (p *Place) Resolve(
	ctx context.Context,
	in PlaceInput,
) (
	folder string,
	err error,
) {
	snapshot, err := p.folders.Tree(ctx, in.Space)
	if err != nil {
		return "", fmt.Errorf("newthread: place %s: read tree: %w", in.Thread, err)
	}
	thread := thread.ID(in.Thread)
	target, drawn, err := targetOf(snapshot.Tree, thread, in)
	if err != nil {
		return "", fmt.Errorf("newthread: place %s: %w", in.Thread, err)
	}
	at, placed := snapshot.Tree.Placement(thread)
	inPlace := placed && at.Folder == target
	if drawn && inPlace {
		return target, nil
	}
	if err := p.move(ctx, in.Thread, target, at.ParentThread); err != nil {
		return "", err
	}
	return target, nil
}

func (p *Place) move(
	ctx context.Context,
	thread string,
	target string,
	parent thread.ID,
) error {
	requestID := fmt.Sprintf("newthread/%s/%s", thread, target)
	ready, err := p.threads.Move(ctx, thread, ledgermove.Move{RequestID: requestID, To: target, ParentID: parent.String()})
	if err != nil {
		return fmt.Errorf("newthread: place %s: move into %s: %w", thread, target, err)
	}
	if !ready {
		return nil
	}
	if err := p.threads.ApplyMove(ctx, thread, requestID, ""); err != nil {
		return fmt.Errorf("newthread: place %s: apply move into %s: %w", thread, target, err)
	}
	return nil
}

func targetOf(
	tree tree.Tree,
	thread thread.ID,
	in PlaceInput,
) (
	target string,
	drawn bool,
	err error,
) {
	owner := domainfolder.ExtensionOwner(in.Owner)
	for _, held := range tree.Folders() {
		if held.Owner() == owner && held.ForThread() == thread {
			return held.ID, true, nil
		}
	}
	if in.Returned == "" {
		return "", false, ErrNotPlaced
	}
	for _, held := range tree.Folders() {
		if returnedBy(held, owner, in.Returned) {
			target, err = readyTarget(held)
			return target, false, err
		}
	}
	return "", false, fmt.Errorf("folder %s: %w", in.Returned, ErrUnknownFolder)
}

func readyTarget(
	held domainfolder.Folder,
) (
	string,
	error,
) {
	if held.State.Kind != domainfolder.StateReady {
		return "", fmt.Errorf("folder %s: %w", held.ID, ErrFolderNotReady)
	}
	return held.ID, nil
}

func returnedBy(
	held domainfolder.Folder,
	owner domainfolder.Owner,
	key string,
) bool {
	ownedByOwner := held.Owner() == owner && !held.Detached
	return ownedByOwner && held.OwnerKey == key
}
