package extui

import (
	"context"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

const (
	needsApprovalMessage = "needs approval"
	settingsMessage      = "%s needs approval in Settings › Extensions"
	foreignPage          = "page of %s may not call actions of %s"
	unknownCaller        = "caller kind %q is not page or direct"
	spaceFailure         = "extui: space %s: %w"
	actionFailure        = "extui: action %s of %s: %w"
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
	call, err := a.callOf(ctx, req)
	if err != nil {
		return result, err
	}
	ran, err := a.actions.Action(ctx, req.Extension, req.Action, origin, call, req.Values)
	if err != nil {
		return result, a.failure(req, err)
	}
	return ActionResult{Value: ran.Value}, nil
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
	if req.SpaceID == "" {
		return call, nil
	}
	held, err := a.spaces.Get(ctx, req.SpaceID)
	if err != nil {
		return call, fmt.Errorf(spaceFailure, req.SpaceID, err)
	}
	call.SpaceID = held.ID
	call.SpaceRoot = held.Root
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
