package contract

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

const originWireFailure = "origin kind %q has no wire form"

func wireContext(
	built model.Context,
) (
	wired wit.Context,
	err error,
) {
	origin, err := wireOrigin(built.Origin)
	if err != nil {
		return wit.Context{}, err
	}
	return wit.Context{
		HostId:          built.HostID,
		SpaceId:         built.SpaceID,
		SpaceRoot:       built.SpaceRoot,
		FolderId:        optional(built.FolderID),
		FolderKey:       optional(built.FolderKey),
		ThreadId:        optional(built.ThreadID),
		Origin:          origin,
		Caller:          optional(built.Caller),
		DeadlineMs:      uint64(built.Deadline.UnixMilli()),
		TraceId:         built.TraceID.String(),
		IdempotencyKey:  optional(built.IdempotencyKey),
		Params:          wireParams(built.Params),
		PendingThreadId: optional(built.PendingThreadID),
		RetryState:      optional(string(built.RetryState)),
		Consent:         wireConsent(built.Consent),
		OwnedFolder:     optional(built.OwnedFolder),
		Cwd:             optional(built.Cwd),
		RetryOf:         optional(built.RetryOf),
	}, nil
}

func optional[T ~string](
	value T,
) (
	present *string,
) {
	if value == "" {
		return nil
	}
	text := string(value)
	return &text
}

func wireOrigin(
	origin domain.Origin,
) (
	wired wit.Origin,
	err error,
) {
	switch origin.Kind() {
	case domain.OriginKindUser:
		return wit.OriginUser{}, nil
	case domain.OriginKindAgent:
		return wit.OriginAgent{Value: origin.Name()}, nil
	case domain.OriginKindEvent:
		return wit.OriginEvent{Value: origin.Name()}, nil
	case domain.OriginKindPage:
		return wit.OriginPage{Value: origin.Name()}, nil
	}
	return nil, model.Invalid{Reason: fmt.Sprintf(originWireFailure, origin.Kind())}
}

func wireParams(
	params []model.Param,
) (
	wired []wit.Tuple2[string, string],
) {
	wired = make([]wit.Tuple2[string, string], 0, len(params))
	for _, param := range params {
		wired = append(wired, wit.Tuple2[string, string]{F0: param.Name, F1: param.Value})
	}
	return wired
}

func wireConsent(
	consent *operation.DeleteConsent,
) (
	wired *wit.DeleteConsent,
) {
	if consent == nil {
		return nil
	}
	value := wit.DeleteConsentKeepWorkAtRisk
	if *consent == operation.DiscardWorkAtRisk {
		value = wit.DeleteConsentDiscardWorkAtRisk
	}
	return &value
}
