package submit

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/submit"
	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type submits struct {
	host Host
}

func NewSubmits(
	host Host,
) interface {
	Submit(
		ctx context.Context,
		call submit.Call,
	) (
		submit.Result,
		error,
	)
} {
	return &submits{host: host}
}

func (s *submits) Submit(
	ctx context.Context,
	call submit.Call,
) (
	result submit.Result,
	err error,
) {
	built, err := s.host.CallIn(ctx, call.Space)
	if err != nil {
		return result, err
	}
	built.FolderID = call.Folder
	built.FolderKey = model.FolderKey(call.OwnerKey)
	built.ThreadID = call.Thread
	built.PendingThreadID = call.Thread
	built.IdempotencyKey = call.Key
	built.Operation = call.Operation
	return submitted(ctx, s.host, call.Ext, call.Submit, origin.UserOrigin(), built, call.Values)
}

func submitted(
	ctx context.Context,
	host Host,
	id extension.ID,
	action string,
	origin origin.Origin,
	call contract.ContextCall,
	values json.RawMessage,
) (
	result submit.Result,
	err error,
) {
	done, err := host.Action(ctx, id, action, origin, call, string(values))
	if err != nil {
		return result, err
	}
	return resultOf(done.Value)
}

func resultOf(
	value string,
) (
	result submit.Result,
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
	return submit.Result{Folder: held.Folder}, nil
}
