package export_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"

	"go.bytecodealliance.org/cm"

	witguest "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

func marshalCall(
	call invocation.Call,
	_ string,
) (
	answer.ActionResult,
	error,
) {
	encoded, err := codec.EncodeJSON(call)
	return answer.ActionResult{Value: string(encoded)}, err
}

func decodedCall(
	t *testing.T,
	context types.Context,
) (call invocation.Call) {
	t.Helper()
	bound(guest.Routes{Actions: map[string]route.ActionFunc{"git.x": marshalCall}})
	result := witguest.Exports.Action("git.x", context, "{}")
	requireEqual(t, result.IsOK(), true)
	requireEqual(t, codec.DecodeJSON([]byte(result.OK().Value), &call), nil)
	return call
}

func fullContext() types.Context {
	return types.Context{
		HostID:          "host-1",
		SpaceID:         "space-1",
		SpaceRoot:       "/spaces/one",
		FolderID:        cm.Some("folder-1"),
		FolderKey:       cm.Some(types.FolderKey("repo:/a")),
		ThreadID:        cm.Some("thread-1"),
		Origin:          types.OriginAgent("claude"),
		Caller:          cm.Some("other"),
		DeadlineMs:      99,
		TraceID:         "trace-1",
		IdempotencyKey:  cm.Some("key-1"),
		Params:          cm.ToList([][2]string{{"mode", "import"}}),
		PendingThreadID: cm.Some("pending-1"),
		RetryState:      cm.Some(types.JSON(`{"x":1}`)),
		Consent:         cm.Some(types.DeleteConsentDiscardWorkAtRisk),
		OwnedFolder:     cm.Some(types.FolderKey("repo:/a/wt")),
		CWD:             cm.Some("/work"),
		RetryOf:         cm.Some(types.FolderKey("repo:/a/failed")),
	}
}

func TestEveryContextFieldIsDecoded(t *testing.T) {
	want := invocation.Call{
		HostID:          "host-1",
		SpaceID:         "space-1",
		SpaceRoot:       "/spaces/one",
		FolderID:        "folder-1",
		FolderKey:       "repo:/a",
		ThreadID:        "thread-1",
		Origin:          invocation.Origin{Kind: invocation.OriginAgent, Name: "claude"},
		Caller:          "other",
		DeadlineMS:      99,
		TraceID:         "trace-1",
		IdempotencyKey:  "key-1",
		Params:          map[string]string{"mode": "import"},
		PendingThreadID: "pending-1",
		RetryState:      `{"x":1}`,
		Consent:         invocation.ConsentDiscard,
		OwnedFolder:     "repo:/a/wt",
		CWD:             "/work",
		RetryOf:         "repo:/a/failed",
	}
	requireEqual(t, decodedCall(t, fullContext()), want)
}

func TestOriginAndConsentVariants(t *testing.T) {
	cases := []struct {
		name    string
		origin  types.Origin
		consent cm.Option[types.DeleteConsent]
		want    invocation.Origin
		keep    invocation.Consent
	}{
		{"user", types.OriginUser(), cm.None[types.DeleteConsent](), invocation.Origin{Kind: invocation.OriginUser}, invocation.ConsentNone},
		{"event", types.OriginEvent("timer:forge-poll"), cm.Some(types.DeleteConsentKeepWorkAtRisk), invocation.Origin{Kind: invocation.OriginEvent, Name: "timer:forge-poll"}, invocation.ConsentKeep},
		{"page", types.OriginPage("review"), cm.None[types.DeleteConsent](), invocation.Origin{Kind: invocation.OriginPage, Name: "review"}, invocation.ConsentNone},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			call := decodedCall(t, types.Context{Origin: tc.origin, Consent: tc.consent})
			requireEqual(t, call.Origin, tc.want)
			requireEqual(t, call.Consent, tc.keep)
		})
	}
}
