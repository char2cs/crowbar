package contract

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const originWireFailure = "origin kind %q has no wire form"

func wireContext(
	built model.Context,
) (
	wired runtime.Context,
	err error,
) {
	source, err := wireOrigin(built.Origin)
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
		Origin:          source,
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
	source origin.Origin,
) (
	wired runtime.Origin,
	err error,
) {
	switch source.Kind() {
	case origin.KindUser:
		return runtime.OriginUser{}, nil
	case origin.KindAgent:
		return runtime.OriginAgent{Value: source.Name()}, nil
	case origin.KindEvent:
		return runtime.OriginEvent{Value: source.Name()}, nil
	case origin.KindPage:
		return runtime.OriginPage{Value: source.Name()}, nil
	}
	return nil, model.Invalid{Reason: fmt.Sprintf(originWireFailure, source.Kind())}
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
	held *consent.DeleteConsent,
) (
	wired *runtime.DeleteConsent,
) {
	if held == nil {
		return nil
	}
	value := runtime.DeleteConsentKeepWorkAtRisk
	if *held == consent.DiscardWorkAtRisk {
		value = runtime.DeleteConsentDiscardWorkAtRisk
	}
	return &value
}
