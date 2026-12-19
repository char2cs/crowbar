package newthread

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type retryRun struct {
	driver *RetryDriver
	in     RetryInput
	op     domainoperation.Operation
	req    CreateRequest
}

func (r *retryRun) owner(
	ctx context.Context,
) (
	folder string,
	err error,
) {
	if r.returned(r.in.Owner) {
		return r.placement(ctx)
	}
	entry, err := r.answer(ctx, r.in.Owner)
	if err != nil {
		return "", err
	}
	call, err := r.ownerCall(ctx, entry)
	if err != nil {
		return "", err
	}
	result, err := r.submit(ctx, entry, call)
	if err != nil {
		return "", err
	}
	folder, err = r.driver.placer.Resolve(ctx, PlaceInput{
		Space:    r.req.Space,
		Thread:   r.req.ID,
		Owner:    r.in.Owner,
		Returned: result.Folder,
	})
	if err != nil {
		return "", fmt.Errorf("newthread: retry %s: place: %w", r.req.ID, err)
	}
	return folder, nil
}

func (r *retryRun) contributor(
	ctx context.Context,
	ext extension.ID,
) error {
	if r.returned(ext) {
		return nil
	}
	entry, err := r.answer(ctx, ext)
	if err != nil {
		return err
	}
	_, err = r.submit(ctx, entry, r.baseCall(entry))
	return err
}

func (r *retryRun) placement(
	ctx context.Context,
) (
	folder string,
	err error,
) {
	snapshot, err := r.driver.folders.Tree(ctx, r.req.Space)
	if err != nil {
		return "", fmt.Errorf("newthread: retry %s: read tree: %w", r.req.ID, err)
	}
	at, placed := snapshot.Tree.Placement(thread.ID(r.req.ID))
	if !placed {
		return "", fmt.Errorf("newthread: retry %s: %w", r.req.ID, ErrNotPlaced)
	}
	return at.Folder, nil
}

func (r *retryRun) returned(
	ext extension.ID,
) bool {
	at := slices.IndexFunc(r.req.Footer, func(held CreateFooter) bool { return held.Ext == ext })
	if at < 0 {
		return false
	}
	id := itemID(r.req.Footer[at])
	return slices.ContainsFunc(r.op.Items, func(item domainoperation.Item) bool {
		return item.ID == id && item.State == domainoperation.Succeeded
	})
}

func (r *retryRun) submit(
	ctx context.Context,
	entry CreateFooter,
	call RetryCall,
) (
	result SubmitResult,
	err error,
) {
	result, err = r.driver.extensions.Submit(ctx, call)
	if err != nil {
		return SubmitResult{}, fmt.Errorf("newthread: retry %s: submit %s of %s: %w", r.req.ID, entry.Submit, entry.Ext, err)
	}
	item := domainoperation.Item{ID: itemID(entry), Label: entry.Submit, State: domainoperation.Succeeded}
	if _, err := r.driver.progress.Progress(ctx, r.req.ID, item); err != nil {
		return SubmitResult{}, fmt.Errorf("newthread: retry %s: record %s of %s: %w", r.req.ID, entry.Submit, entry.Ext, err)
	}
	return result, nil
}

func (r *retryRun) baseCall(
	entry CreateFooter,
) RetryCall {
	values := entry.Values
	if len(values) == 0 {
		values = json.RawMessage(noValues)
	}
	thread := thread.ID(r.req.ID)
	return RetryCall{
		Ext:       entry.Ext,
		Submit:    entry.Submit,
		Values:    values,
		Space:     r.req.Space,
		Folder:    r.req.Folder,
		Thread:    thread,
		Pending:   thread,
		Key:       r.op.AttemptKey(),
		Operation: r.req.ID,
		Origin:    r.op.Origin,
		Consent:   r.op.Consent,
	}
}

func (r *retryRun) ownerCall(
	ctx context.Context,
	entry CreateFooter,
) (
	call RetryCall,
	err error,
) {
	call = r.baseCall(entry)
	snapshot, err := r.driver.folders.Tree(ctx, r.req.Space)
	if err != nil {
		return RetryCall{}, fmt.Errorf("newthread: retry %s: read tree: %w", r.req.ID, err)
	}
	if held, placed := snapshot.Tree.Folder(r.req.Folder); placed {
		call.OwnerKey = held.OwnerKey
	}
	made, found := folderMadeFor(snapshot.Tree, entry.Ext, call.Thread)
	if found {
		call.Pending = ""
		call.RetryOf = made.OwnerKey
		call.RetryState = r.op.RetryState
	}
	return call, nil
}

func folderMadeFor(
	tree tree.Tree,
	owner extension.ID,
	thread thread.ID,
) (
	made domainfolder.Folder,
	found bool,
) {
	for _, held := range tree.Folders() {
		if held.Owner() == domainfolder.ExtensionOwner(owner) && held.ForThread() == thread {
			return held, true
		}
	}
	return domainfolder.Folder{}, false
}
