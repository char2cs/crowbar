package contract

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const notCreated = "only threads this extension created"

func (t *Threads) Post(
	ctx context.Context,
	id string,
	body string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return importResult(witabi.Unit{}, t.post(ctx, domain.ThreadID(id), body)), nil
}

func (t *Threads) post(
	ctx context.Context,
	id domain.ThreadID,
	body string,
) error {
	if _, err := t.authorize(ctx, startsFromUserOrAgent, startRefusal); err != nil {
		return err
	}
	if !t.ports.Creations.CreatedThread(ctx, id) {
		return model.Denied{Denial: model.Refused{Reason: notCreated}}
	}
	if err := t.ports.Poster.Post(ctx, id, body); err != nil {
		return fmt.Errorf(threadsFailure, "post", err)
	}
	return nil
}
