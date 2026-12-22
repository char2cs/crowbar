package placement

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type place struct {
	folders Folders
	threads Threads
}

func New(
	folders Folders,
	threads Threads,
) Placer {
	return &place{folders: folders, threads: threads}
}

func (p *place) Resolve(
	ctx context.Context,
	in input.Placement,
) (
	folder string,
	err error,
) {
	snapshot, err := p.folders.Tree(ctx, in.Space)
	if err != nil {
		return "", fmt.Errorf("newthread: place %s: read tree: %w", in.Thread, err)
	}
	subject := thread.ID(in.Thread)
	target, drawn, err := targetOf(snapshot.Tree, subject, in)
	if err != nil {
		return "", fmt.Errorf("newthread: place %s: %w", in.Thread, err)
	}
	at, placed := snapshot.Tree.Placement(subject)
	inPlace := placed && at.Folder == target
	if drawn && inPlace {
		return target, nil
	}
	if err := p.move(ctx, in.Thread, target, at.ParentThread); err != nil {
		return "", err
	}
	return target, nil
}

func (p *place) move(
	ctx context.Context,
	subject string,
	target string,
	parent thread.ID,
) error {
	requestID := fmt.Sprintf("newthread/%s/%s", subject, target)
	ready, err := p.threads.Move(ctx, subject, ledgermove.Move{RequestID: requestID, To: target, ParentID: parent.String()})
	if err != nil {
		return fmt.Errorf("newthread: place %s: move into %s: %w", subject, target, err)
	}
	if !ready {
		return nil
	}
	if err := p.threads.ApplyMove(ctx, subject, requestID, ""); err != nil {
		return fmt.Errorf("newthread: place %s: apply move into %s: %w", subject, target, err)
	}
	return nil
}

func targetOf(
	layout tree.Tree,
	subject thread.ID,
	in input.Placement,
) (
	target string,
	drawn bool,
	err error,
) {
	owner := domainfolder.ExtensionOwner(in.Owner)
	for _, held := range layout.Folders() {
		if held.Owner() == owner && held.ForThread() == subject {
			return held.ID, true, nil
		}
	}
	if in.Returned == "" {
		return "", false, request.ErrNotPlaced
	}
	for _, held := range layout.Folders() {
		if returnedBy(held, owner, in.Returned) {
			target, err = readyTarget(held)
			return target, false, err
		}
	}
	return "", false, fmt.Errorf("folder %s: %w", in.Returned, request.ErrUnknownFolder)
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
