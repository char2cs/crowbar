package relay

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func (r *deliverRelay) addressed(
	ctx context.Context,
	id extension.ID,
	fact event.Fact,
) (
	event.Fact,
	bool,
	error,
) {
	folderFacts := []event.Name{event.FolderCreated, event.FolderChanged, event.FolderDeleted}
	switch {
	case slices.Contains(folderFacts, fact.Name):
		return fact, ownedFolder(id, fact), nil
	case slices.Contains(threadFacts(), fact.Name):
		return r.ofThread(ctx, id, fact)
	case fact.Name == event.SettingChanged:
		return fact, setting.Key(fact.Target).OwnedBy(id), nil
	case fact.Name == event.PermissionGranted:
		return fact, fact.Target == id.String(), nil
	}
	return fact, true, nil
}

func ownedFolder(
	id extension.ID,
	fact event.Fact,
) bool {
	var record struct {
		Owner string `json:"owner"`
	}
	if json.Unmarshal(fact.Payload, &record) != nil {
		return false
	}
	return record.Owner == id.String()
}

func threadFacts() []event.Name {
	return []event.Name{
		event.ThreadCreated,
		event.ThreadChanged,
		event.ThreadMoved,
		event.ThreadOpened,
		event.ThreadDeleted,
		event.ThreadMoveDue,
	}
}

type threadPayload struct {
	CreatedBy extension.ID `json:"createdBy"`
	FolderID  string       `json:"folderId"`
	From      string       `json:"from"`
}

func (r *deliverRelay) ofThread(
	ctx context.Context,
	id extension.ID,
	fact event.Fact,
) (
	event.Fact,
	bool,
	error,
) {
	var record threadPayload
	if json.Unmarshal([]byte(payloadOf(fact)), &record) != nil {
		return fact, false, nil
	}
	if fact.Name == event.ThreadDeleted {
		return r.madeOrHeld(ctx, id, fact, record.CreatedBy, record.FolderID)
	}
	info, err := r.threads.Get(ctx, thread.ID(fact.Target))
	gone := problem.CodeOf(err) == problem.NotFound
	if err != nil && !gone {
		return fact, false, fmt.Errorf("delivery: read thread %s: %w", fact.Target, err)
	}
	if !gone {
		if fact.Space == "" {
			fact.Space = info.SpaceID
		}
		_, found, holdErr := r.madeOrHeld(ctx, id, fact, info.CreatedBy, info.FolderID)
		if holdErr != nil || found {
			return fact, found, holdErr
		}
	}
	if fact.Name != event.ThreadMoved {
		return fact, false, nil
	}
	return r.madeOrHeld(ctx, id, fact, "", record.From)
}

func (r *deliverRelay) madeOrHeld(
	ctx context.Context,
	id extension.ID,
	fact event.Fact,
	creator extension.ID,
	folderID string,
) (
	event.Fact,
	bool,
	error,
) {
	if creator == id {
		return fact, true, nil
	}
	for folderID != "" {
		found, ok, err := r.folders.Folder(ctx, fact.Space, folderID)
		if err != nil {
			return fact, false, fmt.Errorf("delivery: read folder %s: %w", folderID, err)
		}
		if !ok {
			break
		}
		if !found.Owner().IsUser() {
			return fact, found.Owner().String() == id.String(), nil
		}
		folderID = found.Parent
	}
	return fact, false, nil
}
