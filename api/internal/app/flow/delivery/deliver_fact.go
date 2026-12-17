package delivery

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

const emptyPayload = "{}"

func (r *DeliverRelay) handler(
	id domain.ExtensionID,
) func(ctx context.Context, fact event.Fact) error {
	return func(
		ctx context.Context,
		fact event.Fact,
	) error {
		return settle(r.deliver(ctx, id, fact))
	}
}

func (r *DeliverRelay) deliver(
	ctx context.Context,
	id domain.ExtensionID,
	fact event.Fact,
) error {
	subscribed, err := r.roster.Subscribes(ctx, id, fact.Name)
	if err != nil {
		return fmt.Errorf("delivery: %s subscription to %s: %w", id, fact.Name, err)
	}
	if !subscribed {
		return nil
	}
	call, err := r.callOf(ctx, id, fact)
	if err != nil {
		return err
	}
	if err = r.send(ctx, id, fact, call); err != nil {
		return fmt.Errorf("delivery: deliver %s to %s: %w", fact.Name, id, err)
	}
	return nil
}

func (r *DeliverRelay) send(
	ctx context.Context,
	id domain.ExtensionID,
	fact event.Fact,
	call extension.CallContext,
) error {
	payload := payloadOf(fact)
	if fact.Name.IsSignal() {
		return r.extensions.Signal(ctx, id, fact.Name.String(), fact.Target, payload, call)
	}
	return r.extensions.Event(ctx, id, fact.ID, fact.Name.String(), payload, call)
}

func (r *DeliverRelay) callOf(
	ctx context.Context,
	id domain.ExtensionID,
	fact event.Fact,
) (
	call extension.CallContext,
	err error,
) {
	call.TraceID = fact.Trace
	call.FolderID, call.ThreadID = targetOf(fact)
	if !fact.Name.IsSignal() {
		call.IdempotencyKey, err = domain.NewIdempotencyKey(fact.ID)
		if err != nil {
			return call, fmt.Errorf("delivery: key of %s: %w", fact.Name, err)
		}
	}
	spaceID, err := r.spaceOf(ctx, fact)
	if err != nil || spaceID == "" {
		return call, err
	}
	held, err := r.spaces.Get(ctx, spaceID)
	if err != nil {
		return call, fmt.Errorf("delivery: read space %s: %w", spaceID, err)
	}
	call.SpaceID = held.ID
	call.SpaceRoot = held.Root
	return r.placed(ctx, id, call)
}

func (r *DeliverRelay) spaceOf(
	ctx context.Context,
	fact event.Fact,
) (
	spaceID string,
	err error,
) {
	if fact.Space != "" || fact.Name != event.FsChanged {
		return fact.Space, nil
	}
	spaces, err := r.spaces.List(ctx)
	if err != nil {
		return "", fmt.Errorf("delivery: list spaces for %s: %w", fact.Name, err)
	}
	for _, held := range spaces {
		_, found, lookupErr := r.folders.Folder(ctx, held.ID, fact.Target)
		if lookupErr != nil {
			return "", fmt.Errorf("delivery: read folder %s: %w", fact.Target, lookupErr)
		}
		if found {
			return held.ID, nil
		}
	}
	return "", nil
}

func (r *DeliverRelay) placed(
	ctx context.Context,
	id domain.ExtensionID,
	call extension.CallContext,
) (
	placed extension.CallContext,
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
		call.FolderKey = extension.FolderKey(found.OwnerKey)
	}
	return call, nil
}

func targetOf(
	fact event.Fact,
) (
	folderID string,
	threadID domain.ThreadID,
) {
	folderFacts := []event.Name{event.FolderCreated, event.FolderChanged, event.FolderDeleted, event.FsChanged}
	threadFacts := []event.Name{
		event.ThreadCreated,
		event.ThreadChanged,
		event.ThreadMoved,
		event.ThreadOpened,
		event.ThreadDeleted,
		event.ThreadMoveDue,
	}
	if slices.Contains(folderFacts, fact.Name) {
		return fact.Target, ""
	}
	if slices.Contains(threadFacts, fact.Name) {
		return "", domain.ThreadID(fact.Target)
	}
	return "", ""
}

func payloadOf(
	fact event.Fact,
) string {
	if len(fact.Payload) == 0 {
		return emptyPayload
	}
	return string(fact.Payload)
}
