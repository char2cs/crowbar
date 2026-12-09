package lifecycle

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type DueFacts struct {
	emitter port.Emitter
}

func NewDueFacts(
	emitter port.Emitter,
) *DueFacts {
	return &DueFacts{emitter: emitter}
}

func (f *DueFacts) MoveDue(
	ctx context.Context,
	spaceID string,
	payload DuePayload,
) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("lifecycle: move due: encode: %w", err)
	}
	fact := model.EventFact{Name: model.EventThreadMoveDue, Target: payload.Thread, Space: spaceID, Payload: body}
	if err = f.emitter.Emit(ctx, nil, fact); err != nil {
		return fmt.Errorf("lifecycle: move due: emit: %w", err)
	}
	return nil
}
