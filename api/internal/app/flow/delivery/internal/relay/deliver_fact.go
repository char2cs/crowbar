package relay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

const emptyPayload = "{}"

func (r *deliverRelay) handler(
	id extension.ID,
) func(ctx context.Context, fact event.Fact) error {
	return func(
		ctx context.Context,
		fact event.Fact,
	) error {
		return settle(r.deliver(ctx, id, fact))
	}
}

func (r *deliverRelay) deliver(
	ctx context.Context,
	id extension.ID,
	fact event.Fact,
) error {
	subscribed, err := r.roster.Subscribes(ctx, id, fact.Name)
	if err != nil {
		return fmt.Errorf("delivery: %s subscription to %s: %w", id, fact.Name, err)
	}
	if !subscribed {
		return nil
	}
	admitted, err := r.extensions.Admits(ctx, id, fact.Name.String())
	if err != nil {
		return fmt.Errorf("delivery: %s admission to %s: %w", id, fact.Name, err)
	}
	if !admitted {
		return nil
	}
	fact, mine, err := r.addressed(ctx, id, fact)
	if err != nil {
		return fmt.Errorf("delivery: %s address of %s: %w", id, fact.Name, err)
	}
	if !mine {
		return nil
	}
	if announced(fact) {
		return r.announce(ctx, id, fact)
	}
	fact, err = r.located(ctx, fact)
	if err != nil {
		return err
	}
	if fact.Name == event.FsChanged && fact.Space == "" {
		return nil
	}
	call, err := r.callOf(ctx, id, fact)
	if err != nil {
		return err
	}
	if err = r.send(ctx, id, fact, call); err != nil {
		return r.undelivered(ctx, fact.Name, call, fmt.Errorf("delivery: deliver %s to %s: %w", fact.Name, id, err))
	}
	return nil
}

func (r *deliverRelay) undelivered(
	ctx context.Context,
	name event.Name,
	call shape.CallContext,
	cause error,
) error {
	if name != event.FsChanged || call.Cwd == "" {
		return cause
	}
	present, err := r.paths.Exists(call.Cwd)
	if err != nil {
		return errors.Join(cause, fmt.Errorf("delivery: look for %s: %w", call.Cwd, err))
	}
	if present {
		return cause
	}
	slog.DebugContext(ctx, "delivery: the folder of the fact is gone", "err", cause)
	return nil
}

func announced(
	fact event.Fact,
) bool {
	everywhere := fact.Name == event.SettingChanged && fact.Space == ""
	return everywhere || fact.Name == event.PermissionGranted
}

func (r *deliverRelay) announce(
	ctx context.Context,
	id extension.ID,
	fact event.Fact,
) error {
	if err := r.extensions.Announce(ctx, id, fact.ID, fact.Name.String(), payloadOf(fact)); err != nil {
		return fmt.Errorf("delivery: announce %s to %s: %w", fact.Name, id, err)
	}
	return nil
}

func (r *deliverRelay) send(
	ctx context.Context,
	id extension.ID,
	fact event.Fact,
	call shape.CallContext,
) error {
	payload := payloadOf(fact)
	if fact.Name.IsSignal() {
		return r.extensions.Signal(ctx, id, fact.Name.String(), fact.Target, payload, call)
	}
	return r.extensions.Event(ctx, id, fact.ID, fact.Name.String(), payload, call)
}

func (r *deliverRelay) callOf(
	ctx context.Context,
	id extension.ID,
	fact event.Fact,
) (
	call shape.CallContext,
	err error,
) {
	call.TraceID = fact.Trace
	call.FolderID, call.ThreadID = targetOf(fact)
	call.FolderKey = folderKeyOf(fact, call.FolderID)
	if !fact.Name.IsSignal() {
		call.IdempotencyKey, err = idempotency.NewKey(fact.ID)
		if err != nil {
			return call, fmt.Errorf("delivery: key of %s: %w", fact.Name, err)
		}
	}
	if fact.Space == "" {
		return call, nil
	}
	if fact.Name == event.SpaceDeleted {
		return deletedSpace(call, fact)
	}
	held, err := r.spaces.Get(ctx, fact.Space)
	if problem.CodeOf(err) == problem.NotFound {
		return call, errSpaceGone
	}
	if err != nil {
		return call, fmt.Errorf("delivery: read space %s: %w", fact.Space, err)
	}
	call.SpaceID = held.ID
	call.SpaceRoot = held.Root
	return r.placed(ctx, id, call)
}

func deletedSpace(
	call shape.CallContext,
	fact event.Fact,
) (
	gone shape.CallContext,
	err error,
) {
	var record struct {
		Root string `json:"root"`
	}
	if err := json.Unmarshal(fact.Payload, &record); err != nil {
		return call, fmt.Errorf("delivery: read root of %s: %w", fact.Space, err)
	}
	call.SpaceID = fact.Space
	call.SpaceRoot = record.Root
	return call, nil
}

func (r *deliverRelay) located(
	ctx context.Context,
	fact event.Fact,
) (
	event.Fact,
	error,
) {
	if fact.Space != "" || fact.Name != event.FsChanged {
		return fact, nil
	}
	spaces, err := r.spaces.List(ctx)
	if err != nil {
		return fact, fmt.Errorf("delivery: list spaces for %s: %w", fact.Name, err)
	}
	for _, held := range spaces {
		folderID, found, lookupErr := r.owning(ctx, held.ID, fact.Target)
		if lookupErr != nil {
			return fact, lookupErr
		}
		if found {
			fact.Space = held.ID
			fact.Target = folderID
			return fact, nil
		}
	}
	return fact, nil
}

func (r *deliverRelay) owning(
	ctx context.Context,
	spaceID string,
	target string,
) (
	folderID string,
	found bool,
	err error,
) {
	_, found, err = r.folders.Folder(ctx, spaceID, target)
	if err != nil {
		return "", false, fmt.Errorf("delivery: read folder %s: %w", target, err)
	}
	if found {
		return target, true, nil
	}
	for dir := target; filepath.IsAbs(dir); dir = filepath.Dir(dir) {
		holder, held, pathErr := r.folders.FolderByPath(ctx, spaceID, dir)
		if pathErr != nil {
			return "", false, fmt.Errorf("delivery: read folder at %s: %w", dir, pathErr)
		}
		if held {
			return holder.ID, true, nil
		}
		if dir == filepath.Dir(dir) {
			break
		}
	}
	return "", false, nil
}

func (r *deliverRelay) placed(
	ctx context.Context,
	id extension.ID,
	call shape.CallContext,
) (
	placed shape.CallContext,
	err error,
) {
	if call.FolderID == "" {
		return call, nil
	}
	found, ok, err := r.folders.Folder(ctx, call.SpaceID, call.FolderID)
	if err != nil {
		return call, fmt.Errorf("delivery: read folder %s: %w", call.FolderID, err)
	}
	if !ok {
		return call, nil
	}
	call.Cwd = found.Path
	if found.Owner().String() == id.String() {
		call.FolderKey = shape.FolderKey(found.OwnerKey)
	}
	return call, nil
}

func targetOf(
	fact event.Fact,
) (
	folderID string,
	threadID thread.ID,
) {
	folderFacts := []event.Name{event.FolderCreated, event.FolderChanged, event.FolderDeleted, event.FsChanged}
	if slices.Contains(folderFacts, fact.Name) {
		return fact.Target, ""
	}
	if slices.Contains(threadFacts(), fact.Name) {
		return "", thread.ID(fact.Target)
	}
	return "", ""
}

func folderKeyOf(
	fact event.Fact,
	folderID string,
) shape.FolderKey {
	if folderID == "" || fact.Name.IsSignal() {
		return ""
	}
	var record struct {
		OwnerKey string `json:"ownerKey"`
	}
	if json.Unmarshal(fact.Payload, &record) != nil {
		return ""
	}
	return shape.FolderKey(record.OwnerKey)
}

func payloadOf(
	fact event.Fact,
) string {
	if len(fact.Payload) == 0 {
		return emptyPayload
	}
	return string(fact.Payload)
}
