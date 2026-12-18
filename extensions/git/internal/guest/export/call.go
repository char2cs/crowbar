package export

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

func decodeCall(context types.Context) invocation.Call {
	return invocation.Call{
		HostID:          context.HostID,
		SpaceID:         context.SpaceID,
		SpaceRoot:       context.SpaceRoot,
		FolderID:        context.FolderID.Value(),
		FolderKey:       string(context.FolderKey.Value()),
		ThreadID:        context.ThreadID.Value(),
		Origin:          decodeOrigin(context.Origin),
		Caller:          context.Caller.Value(),
		DeadlineMS:      context.DeadlineMs,
		TraceID:         context.TraceID,
		IdempotencyKey:  context.IdempotencyKey.Value(),
		Params:          decodePairs(context.Params),
		PendingThreadID: context.PendingThreadID.Value(),
		RetryState:      string(context.RetryState.Value()),
		Consent:         decodeConsent(context.Consent),
		OwnedFolder:     string(context.OwnedFolder.Value()),
		CWD:             context.CWD.Value(),
		RetryOf:         string(context.RetryOf.Value()),
	}
}

func decodeCalls(contexts cm.List[types.Context]) (calls []invocation.Call) {
	calls = make([]invocation.Call, 0, contexts.Len())
	for _, context := range contexts.Slice() {
		calls = append(calls, decodeCall(context))
	}
	return calls
}

func decodeOrigin(origin types.Origin) invocation.Origin {
	if name := origin.Agent(); name != nil {
		return invocation.Origin{Kind: invocation.OriginAgent, Name: *name}
	}
	if name := origin.Event(); name != nil {
		return invocation.Origin{Kind: invocation.OriginEvent, Name: *name}
	}
	if name := origin.Page(); name != nil {
		return invocation.Origin{Kind: invocation.OriginPage, Name: *name}
	}
	return invocation.Origin{Kind: invocation.OriginUser}
}

func decodeConsent(option cm.Option[types.DeleteConsent]) invocation.Consent {
	consent := option.Some()
	if consent == nil {
		return invocation.ConsentNone
	}
	if *consent == types.DeleteConsentDiscardWorkAtRisk {
		return invocation.ConsentDiscard
	}
	return invocation.ConsentKeep
}

func decodePairs(pairs cm.List[[2]string]) (decoded map[string]string) {
	decoded = make(map[string]string, pairs.Len())
	for _, pair := range pairs.Slice() {
		decoded[pair[0]] = pair[1]
	}
	return decoded
}
