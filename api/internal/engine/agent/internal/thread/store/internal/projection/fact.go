package projection

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

const firstVersion = 1

func factOf(
	evt asynxModels.Event[record.Record],
	folderID string,
) (
	event.Fact,
	error,
) {
	payload, err := json.Marshal(struct {
		record.Record
		FolderID string `json:"folderId,omitempty"`
	}{evt.Aggregate, folderID})
	if err != nil {
		return event.Fact{}, fmt.Errorf("thread: fact: encode %s: %w", evt.AggregateID, err)
	}
	return event.Fact{
		ID:      fmt.Sprintf("%s/%d", evt.AggregateID, evt.Version),
		Name:    factName(evt),
		Target:  evt.AggregateID,
		Space:   evt.Aggregate.SpaceID,
		Payload: payload,
	}, nil
}

func factName(
	evt asynxModels.Event[record.Record],
) event.Name {
	if evt.EventName == asynxModels.ForgetEventName {
		return event.ThreadDeleted
	}
	if evt.Version == firstVersion {
		return event.ThreadCreated
	}
	return event.ThreadChanged
}
