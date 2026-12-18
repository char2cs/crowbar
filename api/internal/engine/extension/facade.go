package extension

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const footerSurface = "new-thread.footer"

type Footers struct {
	caller *SlotCaller
}

func NewFooters(
	caller *SlotCaller,
) *Footers {
	return &Footers{caller: caller}
}

func (f *Footers) Footer(
	ctx context.Context,
	in domain.PullInput,
) (
	answer domain.PullAnswer,
	err error,
) {
	call := domain.SlotCall{Space: in.Space, Folder: in.Folder, OwnerKey: in.OwnerKey, Mode: domain.SlotModeNew}
	items, err := f.caller.Slot(ctx, in.Ext, footerSurface, call)
	if err != nil {
		return answer, fmt.Errorf("extension: footer of %s: %w", in.Ext, err)
	}
	for _, item := range items {
		if shown, isFooter := item.(runtime.SlotItemFooter); isFooter {
			return answerOf(shown.Value), nil
		}
	}
	return answer, nil
}

func answerOf(
	footer runtime.Footer,
) (
	answer domain.PullAnswer,
) {
	answer.Submit = footer.Submit
	for _, field := range footer.Fields {
		answer.Fields = append(answer.Fields, domain.PullField{ID: field.Id, Default: field.Default})
	}
	return answer
}

const modeParam = "mode"

type SlotCaller struct {
	extension *Extension
}

func NewSlotCaller(
	extension *Extension,
) *SlotCaller {
	return &SlotCaller{extension: extension}
}

func (c *SlotCaller) Slot(
	ctx context.Context,
	id domain.ExtensionID,
	surface string,
	call domain.SlotCall,
) (
	[]runtime.SlotItem,
	error,
) {
	built, err := c.extension.callIn(ctx, call.Space)
	if err != nil {
		return nil, err
	}
	built.FolderID = call.Folder
	built.FolderKey = model.FolderKey(call.OwnerKey)
	built.Params = []model.Param{{Name: modeParam, Value: string(call.Mode)}}
	items, err := c.extension.Slot(ctx, id, surface, []CallContext{built})
	if err != nil || len(items) == 0 {
		return nil, err
	}
	return items[0], nil
}

type Submits struct {
	extension *Extension
}

func NewSubmits(
	extension *Extension,
) *Submits {
	return &Submits{extension: extension}
}

func (s *Submits) Submit(
	ctx context.Context,
	call domain.SubmitCall,
) (
	result domain.SubmitResult,
	err error,
) {
	built, err := s.extension.callIn(ctx, call.Space)
	if err != nil {
		return result, err
	}
	built.FolderID = call.Folder
	built.FolderKey = model.FolderKey(call.OwnerKey)
	built.ThreadID = call.Thread
	built.PendingThreadID = call.Thread
	built.IdempotencyKey = call.Key
	built.Operation = call.Operation
	return s.extension.submit(ctx, call.Ext, call.Submit, domain.UserOrigin(), built, call.Values)
}

func resultOf(
	value string,
) (
	result domain.SubmitResult,
	err error,
) {
	if strings.TrimSpace(value) == "" {
		return result, nil
	}
	var held struct {
		Folder string `json:"folder"`
	}
	if err = json.Unmarshal([]byte(value), &held); err != nil {
		return result, fmt.Errorf("extension: decode submit result: %w", err)
	}
	return domain.SubmitResult{Folder: held.Folder}, nil
}

func (e *Extension) submit(
	ctx context.Context,
	id domain.ExtensionID,
	action string,
	origin domain.Origin,
	call CallContext,
	values json.RawMessage,
) (
	result domain.SubmitResult,
	err error,
) {
	done, err := e.Action(ctx, id, action, origin, call, string(values))
	if err != nil {
		return result, err
	}
	return resultOf(done.Value)
}

type Retries struct {
	extension *Extension
}

func NewRetries(
	extension *Extension,
) *Retries {
	return &Retries{extension: extension}
}

func (r *Retries) Submit(
	ctx context.Context,
	call operation.RetryCall,
) (
	result domain.SubmitResult,
	err error,
) {
	built, err := r.extension.callIn(ctx, call.Space)
	if err != nil {
		return result, err
	}
	consent := call.Consent
	built.FolderID = call.Folder
	built.FolderKey = model.FolderKey(call.OwnerKey)
	built.ThreadID = call.Thread
	built.PendingThreadID = call.Pending
	built.RetryOf = model.FolderKey(call.RetryOf)
	built.RetryState = call.RetryState
	built.IdempotencyKey = call.Key
	built.Operation = call.Operation
	built.Consent = &consent
	return r.extension.submit(ctx, call.Ext, call.Submit, call.Origin, built, call.Values)
}

const (
	removeValues        = "{}"
	removeFolderFailure = "extension: remove folder %s of %s: %w"
	actFolderFailure    = "extension: %s on folder %s of %s: %w"
)

type SpaceOwners struct {
	extension *Extension
}

func NewSpaceOwners(
	extension *Extension,
) *SpaceOwners {
	return &SpaceOwners{extension: extension}
}

func (o *SpaceOwners) Owners() (
	owners []folder.SpaceOwner,
) {
	for _, held := range o.extension.registry.FolderOwners() {
		owners = append(owners, folder.SpaceOwner{
			ID:      held.ID,
			Name:    held.Name,
			Enabled: held.Enabled,
			Removes: held.Remove != "",
		})
	}
	return owners
}

func (o *SpaceOwners) Remove(
	ctx context.Context,
	removal folder.SpaceRemoval,
) error {
	owners := o.extension.registry.FolderOwners()
	index := slices.IndexFunc(owners, func(held registry.FolderOwner) bool { return held.ID == removal.Owner })
	if index < 0 || owners[index].Remove == "" {
		return model.NotFound{What: "remove action of " + removal.Owner.String()}
	}
	call, err := o.extension.callIn(ctx, removal.Folder.Space)
	if err != nil {
		return err
	}
	call.FolderID = removal.Folder.ID
	call.FolderKey = model.FolderKey(removal.Folder.OwnerKey)
	call.IdempotencyKey = removal.Key
	call.Consent = &removal.Consent
	if _, err = o.extension.Action(ctx, removal.Owner, owners[index].Remove, removal.Origin, call, removeValues); err != nil {
		return fmt.Errorf(removeFolderFailure, removal.Folder.ID, removal.Owner, err)
	}
	return nil
}

func (o *SpaceOwners) Act(
	ctx context.Context,
	act folder.SpaceAction,
) error {
	call, err := o.extension.callIn(ctx, act.Folder.Space)
	if err != nil {
		return err
	}
	call.FolderID = act.Folder.ID
	call.FolderKey = model.FolderKey(act.Folder.OwnerKey)
	call.IdempotencyKey = act.Key
	call.Consent = &act.Consent
	call.Operation = act.Operation
	call.RetryState = act.State
	values := act.Values
	if values == "" {
		values = removeValues
	}
	if _, err = o.extension.Action(ctx, act.Owner, act.Action, act.Origin, call, values); err != nil {
		return fmt.Errorf(actFolderFailure, act.Action, act.Folder.ID, act.Owner, err)
	}
	return nil
}

type Revisions struct {
	extension *Extension
}

func NewRevisions(
	extension *Extension,
) *Revisions {
	return &Revisions{extension: extension}
}

func (r *Revisions) Advance(
	space string,
) uint64 {
	revision, err := r.extension.decorations.Advance(context.Background(), space)
	if err != nil {
		r.extension.logger.Error("extension: advance slot revision", slog.String("space", space), slog.Any("error", err))
		return 0
	}
	return revision
}

type FolderConstraints struct {
	extension *Extension
}

func NewFolderConstraints(
	extension *Extension,
) *FolderConstraints {
	return &FolderConstraints{extension: extension}
}

func (c *FolderConstraints) Constraints(
	ctx context.Context,
	owner string,
	folderKey string,
) (
	rules []domain.ConstraintRule,
	err error,
) {
	held, err := c.extension.Constraints(ctx, domain.ExtensionID(owner), folderKey)
	if err != nil {
		return nil, err
	}
	for _, rule := range held {
		rules = append(rules, domain.ConstraintRule{
			On:     string(rule.On),
			Effect: string(rule.Effect),
			Reason: rule.Reason,
		})
	}
	return rules, nil
}

type CatalogueSource struct {
	extension *Extension
}

func NewCatalogueSource(
	extension *Extension,
) *CatalogueSource {
	return &CatalogueSource{extension: extension}
}

func (s *CatalogueSource) Catalogue() (
	view domain.CatalogueView,
) {
	held := s.extension.Catalogue()
	view = domain.CatalogueView{Revision: held.Revision, Interfaces: make([]domain.CatalogueInterfaceView, 0, len(held.Interfaces))}
	for _, provision := range held.Interfaces {
		view.Interfaces = append(view.Interfaces, interfaceView(provision))
	}
	return view
}

func interfaceView(
	provision registry.Provision,
) (
	view domain.CatalogueInterfaceView,
) {
	view = domain.CatalogueInterfaceView{
		Interface: provision.Interface,
		Version:   provision.Version,
		Provider:  provision.Provider.String(),
		Available: provision.Available,
		Functions: make([]string, 0, len(provision.Functions)),
		Events:    make([]domain.CatalogueEventView, 0, len(provision.Events)),
	}
	for _, function := range provision.Functions {
		view.Functions = append(view.Functions, function.Name)
	}
	for _, event := range provision.Events {
		view.Events = append(view.Events, domain.CatalogueEventView{Name: event.Name, Schema: event.Schema})
	}
	return view
}

type Statuses struct {
	extension *Extension
}

func NewStatuses(
	extension *Extension,
) *Statuses {
	return &Statuses{extension: extension}
}

func (s *Statuses) Status(
	id domain.ExtensionID,
) (
	view domain.ExtensionStatus,
	err error,
) {
	status, err := s.extension.Status(id)
	if err != nil {
		return view, err
	}
	return domain.ExtensionStatus{
		Instances:    status.Instances,
		MemoryBytes:  status.Memory,
		Calls:        status.Calls,
		Timeouts:     status.Timeouts,
		Crashes:      status.Crashes,
		CacheEntries: status.CacheEntries,
		LastLimit:    status.LastLimit,
		P50Millis:    status.P50.Milliseconds(),
		P95Millis:    status.P95.Milliseconds(),
	}, nil
}

type BootPass struct {
	extension *Extension
}

func NewBootPass(
	extension *Extension,
) *BootPass {
	return &BootPass{extension: extension}
}

func (p *BootPass) Run(
	ctx context.Context,
) error {
	_, err := p.extension.Boot(ctx)
	return err
}
