package retrial

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrieval"
	"github.com/char2cs/crowbar/api/internal/domain/extension"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"

	"github.com/char2cs/crowbar/api/internal/domain/extension/submit"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type retryRun struct {
	driver *retryDriver
	in     input.Retry
	op     domainoperation.Operation
	req    request.Request
}

func (r *retryRun) owner(
	ctx context.Context,
) (
	folder string,
	err error,
) {
	if r.returned(r.in.Owner) {
		at, failed, err := r.returnedFolder(ctx)
		if err != nil || !failed {
			return at, err
		}
	}
	held, err := r.heldIn(ctx)
	if err != nil {
		return "", err
	}
	entry, err := r.answer(ctx, r.in.Owner, held.OwnerKey)
	if err != nil {
		return "", err
	}
	outgoing, err := r.ownerCall(ctx, entry)
	if err != nil {
		return "", err
	}
	result, err := r.submit(ctx, entry, outgoing)
	if err != nil {
		return "", err
	}
	folder, err = r.driver.placer.Resolve(ctx, input.Placement{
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
	entry, err := r.answer(ctx, ext, "")
	if errors.Is(err, retrieval.ErrNoFooter) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = r.submit(ctx, entry, r.baseCall(entry))
	return err
}

func (r *retryRun) returnedFolder(
	ctx context.Context,
) (
	folder string,
	failed bool,
	err error,
) {
	snapshot, err := r.driver.folders.Tree(ctx, r.req.Space)
	if err != nil {
		return "", false, fmt.Errorf("newthread: retry %s: read tree: %w", r.req.ID, err)
	}
	subject := thread.ID(r.req.ID)
	at, placed := snapshot.Tree.Placement(subject)
	held, found := folderMadeFor(snapshot.Tree, r.in.Owner, subject)
	if !found && placed {
		held, found = snapshot.Tree.Folder(at.Folder)
	}
	owned := found && held.Owner() == domainfolder.ExtensionOwner(r.in.Owner)
	if owned && held.State.Kind == domainfolder.StateFailed {
		return held.ID, true, nil
	}
	if !placed {
		return "", false, fmt.Errorf("newthread: retry %s: %w", r.req.ID, request.ErrNotPlaced)
	}
	return at.Folder, false, nil
}

func (r *retryRun) answer(
	ctx context.Context,
	ext extension.ID,
	ownerKey string,
) (
	entry request.Footer,
	err error,
) {
	at := slices.IndexFunc(r.req.Footer, func(held request.Footer) bool { return held.Ext == ext })
	if at >= 0 {
		return r.req.Footer[at], nil
	}
	entry, err = r.driver.puller.Entry(ctx, input.Retrieval{Ext: ext, Space: r.req.Space, Folder: r.req.Folder, OwnerKey: ownerKey})
	if err != nil {
		return request.Footer{}, fmt.Errorf("newthread: retry %s: %w", r.req.ID, err)
	}
	r.req.Footer = append(slices.Clone(r.req.Footer), entry)
	if err := r.store(ctx); err != nil {
		return request.Footer{}, err
	}
	return entry, nil
}

func (r *retryRun) store(
	ctx context.Context,
) error {
	intent, err := json.Marshal(r.req)
	if err != nil {
		return fmt.Errorf("newthread: retry %s: intent: %w", r.req.ID, err)
	}
	stored := fact.Intent{
		Origin:        r.op.Origin,
		Action:        &call.Action{ID: domainoperation.ThreadCreate.String(), Target: r.req.ID, Values: intent},
		Consent:       r.op.Consent,
		ResumeConsent: r.op.ResumeConsent,
	}
	if err := r.driver.intents.Store(ctx, r.req.ID, stored); err != nil {
		return fmt.Errorf("newthread: retry %s: store intent: %w", r.req.ID, err)
	}
	return nil
}

func (r *retryRun) returned(
	ext extension.ID,
) bool {
	at := slices.IndexFunc(r.req.Footer, func(held request.Footer) bool { return held.Ext == ext })
	if at < 0 {
		return false
	}
	id := request.ItemID(r.req.Footer[at])
	return slices.ContainsFunc(r.op.Items, func(item domainoperation.Item) bool {
		return item.ID == id && item.State == domainoperation.Succeeded
	})
}

func (r *retryRun) submit(
	ctx context.Context,
	entry request.Footer,
	outgoing call.RetryCall,
) (
	result submit.Result,
	err error,
) {
	result, err = r.driver.extensions.Submit(ctx, outgoing)
	if err != nil {
		return submit.Result{}, fmt.Errorf("newthread: retry %s: submit %s of %s: %w", r.req.ID, entry.Submit, entry.Ext, err)
	}
	item := domainoperation.Item{ID: request.ItemID(entry), Label: entry.Submit, State: domainoperation.Succeeded}
	err = r.driver.attempts.During(ctx, r.req.ID, r.op.Attempt, func() error {
		_, err := r.driver.progress.Progress(ctx, r.req.ID, item)
		return err
	})
	if err != nil {
		return submit.Result{}, fmt.Errorf("newthread: retry %s: record %s of %s: %w", r.req.ID, entry.Submit, entry.Ext, err)
	}
	return result, nil
}

func (r *retryRun) baseCall(
	entry request.Footer,
) call.RetryCall {
	values := entry.Values
	if len(values) == 0 {
		values = json.RawMessage(request.NoValues)
	}
	subject := thread.ID(r.req.ID)
	return call.RetryCall{
		Ext:       entry.Ext,
		Submit:    entry.Submit,
		Values:    values,
		Space:     r.req.Space,
		Folder:    r.req.Folder,
		Thread:    subject,
		Pending:   subject,
		Key:       r.op.AttemptKey(),
		Operation: r.req.ID,
		Origin:    r.op.Origin,
		Consent:   r.op.Consent,
	}
}

func (r *retryRun) ownerCall(
	ctx context.Context,
	entry request.Footer,
) (
	outgoing call.RetryCall,
	err error,
) {
	outgoing = r.baseCall(entry)
	snapshot, err := r.driver.folders.Tree(ctx, r.req.Space)
	if err != nil {
		return call.RetryCall{}, fmt.Errorf("newthread: retry %s: read tree: %w", r.req.ID, err)
	}
	held, _ := snapshot.Tree.Folder(r.req.Folder)
	outgoing.OwnerKey = held.OwnerKey
	made, found := folderMadeFor(snapshot.Tree, entry.Ext, outgoing.Thread)
	if found {
		outgoing.Pending = ""
		outgoing.RetryOf = made.OwnerKey
		outgoing.RetryState = r.op.RetryState
	}
	return outgoing, nil
}

func (r *retryRun) heldIn(
	ctx context.Context,
) (
	held domainfolder.Folder,
	err error,
) {
	snapshot, err := r.driver.folders.Tree(ctx, r.req.Space)
	if err != nil {
		return domainfolder.Folder{}, fmt.Errorf("newthread: retry %s: read tree: %w", r.req.ID, err)
	}
	held, _ = snapshot.Tree.Folder(r.req.Folder)
	return held, nil
}

func folderMadeFor(
	layout tree.Tree,
	owner extension.ID,
	subject thread.ID,
) (
	made domainfolder.Folder,
	found bool,
) {
	for _, held := range layout.Folders() {
		if held.Owner() == domainfolder.ExtensionOwner(owner) && held.ForThread() == subject {
			return held, true
		}
	}
	return domainfolder.Folder{}, false
}
