package threadhost

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const notCreated = "only threads this extension created"

func (t *threads) Post(
	ctx context.Context,
	id string,
	body string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return witresult.ImportResult(witabi.Unit{}, t.post(ctx, thread.ID(id), body)), nil
}

func (t *threads) post(
	ctx context.Context,
	id thread.ID,
	body string,
) error {
	if _, err := t.authorize(ctx, startsFromUserOrAgent, startRefusal); err != nil {
		return err
	}
	if !t.ports.Creations.CreatedThread(ctx, id) {
		return verdict.Denied{Denial: verdict.Refuse(notCreated)}
	}
	if err := t.ports.Poster.Post(ctx, id, body); err != nil {
		return fmt.Errorf(threadsFailure, "post", err)
	}
	return nil
}
