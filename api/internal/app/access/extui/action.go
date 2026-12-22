package extui

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model/extuiview"
	"github.com/char2cs/crowbar/api/internal/app/model/followupview"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

const (
	settingsMessage      = "%s needs approval in Settings › Extensions"
	foreignPage          = "page of %s may not call actions of %s"
	unknownCaller        = "caller kind %q is not page or direct"
	spaceFailure         = "extui: space %s: %w"
	folderFailure        = "extui: folder %s: %w"
	actionFailure        = "extui: action %s of %s: %w"
	heldNeedsFolder      = "action %s is stored: folderId and spaceId are required"
)

func (a *service) Action(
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
	built, err := a.callOf(ctx, req)
	if err != nil {
		return result, err
	}
	ran, err := a.actions.Action(ctx, req.Extension, req.Action, origin, built, req.Values)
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

func (a *service) callOf(
	ctx context.Context,
	req extuiview.ActionRequest,
) (
	built shape.CallContext,
	err error,
) {
	built.FolderID = req.FolderID
	built.ThreadID = thread.ID(req.ThreadID)
	built.Consent = req.Consent
	built.TraceID, _ = trace.IDFrom(ctx)
	if req.SpaceID == "" {
		return built, nil
	}
	held, err := a.spaces.Get(ctx, req.SpaceID)
	if err != nil {
		return built, fmt.Errorf(spaceFailure, req.SpaceID, err)
	}
	built.SpaceID = held.ID
	built.SpaceRoot = held.Root
	return a.placed(ctx, req, built)
}

func (a *service) placed(
	ctx context.Context,
	req extuiview.ActionRequest,
	built shape.CallContext,
) (
	placed shape.CallContext,
	err error,
) {
	if req.FolderID == "" {
		return built, nil
	}
	found, ok, err := a.folders.Folder(ctx, req.SpaceID, req.FolderID)
	if err != nil {
		return built, fmt.Errorf(folderFailure, req.FolderID, err)
	}
	if !ok {
		return built, nil
	}
	built.Cwd = found.Path
	if found.Owner().String() == req.Extension.String() {
		built.FolderKey = shape.FolderKey(found.OwnerKey)
	}
	return built, nil
}

func (a *service) failure(
	req extuiview.ActionRequest,
	err error,
) error {
	if !needsApproval(err) {
		return fmt.Errorf(actionFailure, req.Action, req.Extension, err)
	}
	name, _ := a.presence.Display(req.Extension)
	return &problem.Error{
		Code:    problem.NeedsApproval,
		Message: fmt.Sprintf(settingsMessage, labelOf(name, req.Extension)),
		Data:    map[string]any{problem.ExtensionDataKey: req.Extension.String()},
	}
}

func needsApproval(
	err error,
) bool {
	return problem.CodeOf(err) == problem.NeedsApproval
}

func (a *service) isHeld(
	req extuiview.ActionRequest,
) bool {
	return req.Caller.Kind == extuiview.CallerDirect && a.actions.HeldAction(req.Extension, req.Action)
}

func (a *service) hold(
	ctx context.Context,
	req extuiview.ActionRequest,
) error {
	err := a.store(ctx, req)
	if err == nil {
		return nil
	}
	return a.failure(req, err)
}

func (a *service) store(
	ctx context.Context,
	req extuiview.ActionRequest,
) error {
	if req.FolderID == "" || req.SpaceID == "" {
		return problem.New(problem.InvalidArgument, fmt.Sprintf(heldNeedsFolder, req.Action))
	}
	chosen := consent.KeepWorkAtRisk
	if req.Consent != nil {
		chosen = *req.Consent
	}
	resume := chosen
	if req.ResumeConsent != nil {
		resume = *req.ResumeConsent
	}
	return a.holds.Hold(ctx, call.HoldRequest{
		ID:            req.OperationID,
		Action:        req.Action,
		Space:         req.SpaceID,
		Folder:        req.FolderID,
		Values:        json.RawMessage(req.Values),
		Consent:       chosen,
		ResumeConsent: resume,
	})
}

func followUpOf(
	then *wittypes.FollowUp,
) (
	view *followupview.View,
) {
	if then == nil {
		return nil
	}
	switch f := (*then).(type) {
	case wittypes.FollowUpOpenIdeTab:
		return &followupview.View{Kind: followupview.OpenIDETab, Tab: f.Value.F0, Params: paramsOf(f.Value.F1)}
	case wittypes.FollowUpOpenThread:
		return &followupview.View{Kind: followupview.OpenThread, Thread: f.Value}
	case wittypes.FollowUpEnterFolder:
		return &followupview.View{Kind: followupview.EnterFolder, Folder: f.Value}
	case wittypes.FollowUpRevealFolder:
		return &followupview.View{Kind: followupview.RevealFolder, Folder: f.Value}
	case wittypes.FollowUpShowPanel:
		return &followupview.View{Kind: followupview.ShowPanel, Panel: f.Value}
	case wittypes.FollowUpOpenNewThread:
		return &followupview.View{Kind: followupview.OpenNewThread, Parent: f.Value.Parent, Mode: f.Value.Mode}
	case wittypes.FollowUpAttach:
		return &followupview.View{Kind: followupview.Attach, AttachmentType: f.Value.F0, Blob: f.Value.F1}
	}
	return nil
}

func paramsOf(
	pairs []witabi.Tuple2[string, string],
) (
	params []followupview.ParamView,
) {
	for _, pair := range pairs {
		params = append(params, followupview.ParamView{ID: pair.F0, Value: pair.F1})
	}
	return params
}
