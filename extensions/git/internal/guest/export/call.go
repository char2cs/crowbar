package export

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

func decodeCall(
	release handover.Release,
	context types.Context,
) invocation.Call {
	return invocation.Call{
		HostID:          handover.Text(release, context.HostID),
		SpaceID:         handover.Text(release, context.SpaceID),
		SpaceRoot:       handover.Text(release, context.SpaceRoot),
		FolderID:        handover.Text(release, context.FolderID.Value()),
		FolderKey:       string(handover.Text(release, context.FolderKey.Value())),
		ThreadID:        handover.Text(release, context.ThreadID.Value()),
		Origin:          decodeOrigin(release, context.Origin),
		Caller:          handover.Text(release, context.Caller.Value()),
		DeadlineMS:      context.DeadlineMs,
		TraceID:         handover.Text(release, context.TraceID),
		IdempotencyKey:  handover.Text(release, context.IdempotencyKey.Value()),
		Params:          decodePairs(release, context.Params),
		PendingThreadID: handover.Text(release, context.PendingThreadID.Value()),
		RetryState:      string(handover.Text(release, context.RetryState.Value())),
		Consent:         decodeConsent(context.Consent),
		OwnedFolder:     string(handover.Text(release, context.OwnedFolder.Value())),
		CWD:             handover.Text(release, context.CWD.Value()),
		RetryOf:         string(handover.Text(release, context.RetryOf.Value())),
	}
}

func decodeCalls(
	release handover.Release,
	contexts cm.List[types.Context],
) []invocation.Call {
	return handover.Records(release, contexts, decodeCall)
}

func decodeOrigin(
	release handover.Release,
	origin types.Origin,
) invocation.Origin {
	if name := origin.Agent(); name != nil {
		return invocation.Origin{Kind: invocation.OriginAgent, Name: handover.Text(release, *name)}
	}
	if name := origin.Event(); name != nil {
		return invocation.Origin{Kind: invocation.OriginEvent, Name: handover.Text(release, *name)}
	}
	if name := origin.Page(); name != nil {
		return invocation.Origin{Kind: invocation.OriginPage, Name: handover.Text(release, *name)}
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

func decodePairs(
	release handover.Release,
	pairs cm.List[[2]string],
) (decoded map[string]string) {
	decoded = make(map[string]string, pairs.Len())
	for _, pair := range handover.Records(release, pairs, handover.Pair) {
		decoded[pair[0]] = pair[1]
	}
	return decoded
}
