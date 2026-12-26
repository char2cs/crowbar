package scope

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const originWireFailure = "origin kind %q has no wire form"

func WireContext(
	built model.Context,
) (
	wired wittypes.Context,
	err error,
) {
	source, err := wireOrigin(built.Origin)
	if err != nil {
		return wittypes.Context{}, err
	}
	return wittypes.Context{
		HostId:          built.HostID,
		SpaceId:         built.SpaceID,
		SpaceRoot:       built.SpaceRoot,
		FolderId:        Optional(built.FolderID),
		FolderKey:       Optional(built.FolderKey),
		ThreadId:        Optional(built.ThreadID),
		Origin:          source,
		Caller:          Optional(built.Caller),
		DeadlineMs:      uint64(built.Deadline.UnixMilli()),
		TraceId:         built.TraceID.String(),
		IdempotencyKey:  Optional(built.IdempotencyKey),
		Params:          wireParams(built.Params),
		PendingThreadId: Optional(built.PendingThreadID),
		RetryState:      Optional(string(built.RetryState)),
		Consent:         wireConsent(built.Consent),
		OwnedFolder:     Optional(built.OwnedFolder),
		Cwd:             Optional(built.Cwd),
		RetryOf:         Optional(built.RetryOf),
	}, nil
}

func Optional[T ~string](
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

func Text(
	present *string,
) (
	value string,
) {
	if present == nil {
		return ""
	}
	return *present
}

func wireOrigin(
	source event.Origin,
) (
	wired wittypes.Origin,
	err error,
) {
	switch source.Kind() {
	case event.OriginKindUser:
		return wittypes.OriginUser{}, nil
	case event.OriginKindAgent:
		return wittypes.OriginAgent{Value: source.Name()}, nil
	case event.OriginKindEvent:
		return wittypes.OriginEvent{Value: source.Name()}, nil
	case event.OriginKindPage:
		return wittypes.OriginPage{Value: source.Name()}, nil
	}
	return nil, fault.Invalid{Reason: fmt.Sprintf(originWireFailure, source.Kind())}
}

func wireParams(
	params []model.Param,
) (
	wired []witabi.Tuple2[string, string],
) {
	wired = make([]witabi.Tuple2[string, string], 0, len(params))
	for _, param := range params {
		wired = append(wired, witabi.Tuple2[string, string]{F0: param.Name, F1: param.Value})
	}
	return wired
}

func wireConsent(
	held *consent.DeleteConsent,
) (
	wired *wittypes.DeleteConsent,
) {
	if held == nil {
		return nil
	}
	value := wittypes.DeleteConsentKeepWorkAtRisk
	if *held == consent.DiscardWorkAtRisk {
		value = wittypes.DeleteConsentDiscardWorkAtRisk
	}
	return &value
}
