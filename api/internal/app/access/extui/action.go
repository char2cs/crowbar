package extui

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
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
	req ActionRequest,
) (
	result ActionResult,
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
	return ActionResult{Value: ran.Value, Then: followUpOf(ran.Then)}, nil
}

func originOf(
	req ActionRequest,
) (
	origin domain.Origin,
	err error,
) {
	switch req.Caller.Kind {
	case CallerDirect:
		return domain.UserOrigin(), nil
	case CallerPage:
		return pageOrigin(req)
	}
	return origin, problem.New(problem.InvalidArgument, fmt.Sprintf(unknownCaller, req.Caller.Kind))
}

func pageOrigin(
	req ActionRequest,
) (
	origin domain.Origin,
	err error,
) {
	if req.Caller.Page != req.Extension {
		return origin, problem.New(problem.Forbidden, fmt.Sprintf(foreignPage, req.Caller.Page, req.Extension))
	}
	return domain.NewOrigin(domain.OriginKindPage, req.Caller.Page.String())
}

func (a *Access) callOf(
	ctx context.Context,
	req ActionRequest,
) (
	call extension.CallContext,
	err error,
) {
	call.FolderID = req.FolderID
	call.ThreadID = domain.ThreadID(req.ThreadID)
	call.Consent = req.Consent
	call.TraceID, _ = domain.TraceIDFrom(ctx)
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
	req ActionRequest,
	call extension.CallContext,
) (
	placed extension.CallContext,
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
		call.FolderKey = extension.FolderKey(found.OwnerKey)
	}
	return call, nil
}

func (a *Access) failure(
	req ActionRequest,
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
	req ActionRequest,
) bool {
	return req.Caller.Kind == CallerDirect && a.presence.HeldAction(req.Extension, req.Action)
}

func (a *Access) hold(
	ctx context.Context,
	req ActionRequest,
) error {
	err := a.store(ctx, req)
	if err == nil {
		return nil
	}
	return a.failure(req, err)
}

func (a *Access) store(
	ctx context.Context,
	req ActionRequest,
) error {
	if req.FolderID == "" || req.SpaceID == "" {
		return problem.New(problem.InvalidArgument, fmt.Sprintf(heldNeedsFolder, req.Action))
	}
	consent := operation.KeepWorkAtRisk
	if req.Consent != nil {
		consent = *req.Consent
	}
	resume := consent
	if req.ResumeConsent != nil {
		resume = *req.ResumeConsent
	}
	return a.holds.Hold(ctx, operation.HoldRequest{
		ID:            req.OperationID,
		Action:        req.Action,
		Space:         req.SpaceID,
		Folder:        req.FolderID,
		Values:        json.RawMessage(req.Values),
		Consent:       consent,
		ResumeConsent: resume,
	})
}
