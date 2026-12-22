package extui

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/app/model/extuiview"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

const (
	needsApprovalMessage = "needs approval"
	settingsMessage      = "%s needs approval in Settings › Extensions"
	foreignPage          = "page of %s may not call actions of %s"
	unknownCaller        = "caller kind %q is not page or direct"
	spaceFailure         = "extui: space %s: %w"
	folderFailure        = "extui: folder %s: %w"
	actionFailure        = "extui: action %s of %s: %w"
	heldNeedsFolder      = "action %s is stored: folderId and spaceId are required"
)

func (a *Access) Action(
	ctx context.Context,
	req extuiview.ActionRequest,
) (
	result extuiview.ActionResult,
	err error,
) {
	origin, err := originOf(req)
	if err != nil {
		return result, err
	}
	if err = a.requireOn(req.Extension); err != nil {
		return result, err
	}
	if a.isHeld(req) {
		return result, a.hold(ctx, req)
	}
	call, err := a.callOf(ctx, req)
	if err != nil {
		return result, err
	}
	ran, err := a.actions.Action(ctx, req.Extension, req.Action, origin, call, req.Values)
	if err != nil {
		return result, a.failure(req, err)
	}
	return extuiview.ActionResult{Value: ran.Value, Then: followUpOf(ran.Then)}, nil
}

func originOf(
	req extuiview.ActionRequest,
) (
	source event.Origin,
	err error,
) {
	switch req.Caller.Kind {
	case extuiview.CallerDirect:
		return event.UserOrigin(), nil
	case extuiview.CallerPage:
		return pageOrigin(req)
	}
	return source, problem.New(problem.InvalidArgument, fmt.Sprintf(unknownCaller, req.Caller.Kind))
}

func pageOrigin(
	req extuiview.ActionRequest,
) (
	source event.Origin,
	err error,
) {
	if req.Caller.Page != req.Extension {
		return source, problem.New(problem.Forbidden, fmt.Sprintf(foreignPage, req.Caller.Page, req.Extension))
	}
	return event.NewOrigin(event.OriginKindPage, req.Caller.Page.String())
}

func (a *Access) callOf(
	ctx context.Context,
	req extuiview.ActionRequest,
) (
	call shape.CallContext,
	err error,
) {
	call.FolderID = req.FolderID
	call.ThreadID = thread.ID(req.ThreadID)
	call.Consent = req.Consent
	call.TraceID, _ = trace.IDFrom(ctx)
	if req.SpaceID == "" {
		return call, nil
	}
	held, err := a.spaces.Get(ctx, req.SpaceID)
	if err != nil {
		return call, fmt.Errorf(spaceFailure, req.SpaceID, err)
	}
	call.SpaceID = held.ID
	call.SpaceRoot = held.Root
	return a.placed(ctx, req, call)
}

func (a *Access) placed(
	ctx context.Context,
	req extuiview.ActionRequest,
	call shape.CallContext,
) (
	placed shape.CallContext,
	err error,
) {
	if req.FolderID == "" {
		return call, nil
	}
	found, ok, err := a.folders.Folder(ctx, req.SpaceID, req.FolderID)
	if err != nil {
		return call, fmt.Errorf(folderFailure, req.FolderID, err)
	}
	if !ok {
		return call, nil
	}
	call.Cwd = found.Path
	if found.Owner().String() == req.Extension.String() {
		call.FolderKey = shape.FolderKey(found.OwnerKey)
	}
	return call, nil
}

func (a *Access) failure(
	req extuiview.ActionRequest,
	err error,
) error {
	if !needsApproval(err) {
		return fmt.Errorf(actionFailure, req.Action, req.Extension, err)
	}
	name, _ := a.presence.Display(req.Extension)
	return problem.New(problem.Forbidden, fmt.Sprintf(settingsMessage, labelOf(name, req.Extension)))
}

func needsApproval(
	err error,
) bool {
	return problem.CodeOf(err) == problem.Forbidden && strings.Contains(err.Error(), needsApprovalMessage)
}

func (a *Access) isHeld(
	req extuiview.ActionRequest,
) bool {
	return req.Caller.Kind == extuiview.CallerDirect && a.actions.HeldAction(req.Extension, req.Action)
}

func (a *Access) hold(
	ctx context.Context,
	req extuiview.ActionRequest,
) error {
	err := a.store(ctx, req)
	if err == nil {
		return nil
	}
	return a.failure(req, err)
}

func (a *Access) store(
	ctx context.Context,
	req extuiview.ActionRequest,
) error {
	if req.FolderID == "" || req.SpaceID == "" {
		return problem.New(problem.InvalidArgument, fmt.Sprintf(heldNeedsFolder, req.Action))
	}
	consent := consent.KeepWorkAtRisk
	if req.Consent != nil {
		consent = *req.Consent
	}
	resume := consent
	if req.ResumeConsent != nil {
		resume = *req.ResumeConsent
	}
	return a.holds.Hold(ctx, call.HoldRequest{
		ID:            req.OperationID,
		Action:        req.Action,
		Space:         req.SpaceID,
		Folder:        req.FolderID,
		Values:        json.RawMessage(req.Values),
		Consent:       consent,
		ResumeConsent: resume,
	})
}
