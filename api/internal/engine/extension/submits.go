package extension

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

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
