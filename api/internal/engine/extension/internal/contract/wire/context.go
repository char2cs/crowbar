package wire

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const originWireFailure = "origin kind %q has no wire form"

func Context(
	built model.Context,
) (
	wired runtime.Context,
	err error,
) {
	origin, err := wireOrigin(built.Origin)
	if err != nil {
		return runtime.Context{}, err
	}
	return runtime.Context{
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
	wired runtime.Origin,
	err error,
) {
	switch origin.Kind() {
	case domain.OriginKindUser:
		return runtime.OriginUser{}, nil
	case domain.OriginKindAgent:
		return runtime.OriginAgent{Value: origin.Name()}, nil
	case domain.OriginKindEvent:
		return runtime.OriginEvent{Value: origin.Name()}, nil
	case domain.OriginKindPage:
		return runtime.OriginPage{Value: origin.Name()}, nil
	}
	return nil, fault.Invalid{Reason: fmt.Sprintf(originWireFailure, origin.Kind())}
}

func wireParams(
	params []model.Param,
) (
	wired []runtime.Tuple2[string, string],
) {
	wired = make([]runtime.Tuple2[string, string], 0, len(params))
	for _, param := range params {
		wired = append(wired, runtime.Tuple2[string, string]{F0: param.Name, F1: param.Value})
	}
	return wired
}

func wireConsent(
	consent *operation.DeleteConsent,
) (
	wired *runtime.DeleteConsent,
) {
	if consent == nil {
		return nil
	}
	value := runtime.DeleteConsentKeepWorkAtRisk
	if *consent == operation.DiscardWorkAtRisk {
		value = runtime.DeleteConsentDiscardWorkAtRisk
	}
	return &value
}
