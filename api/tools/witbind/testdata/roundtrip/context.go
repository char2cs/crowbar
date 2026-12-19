//go:build roundtrip

package roundtrip

import (
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

const deadlineMs = uint64(1)<<40 | 123

func FullContext() bindings.Context {
	consent := bindings.DeleteConsentDiscardWorkAtRisk
	return bindings.Context{
		HostId:          "host-1",
		SpaceId:         "space-1",
		SpaceRoot:       "/root",
		FolderId:        ptr("fid"),
		FolderKey:       ptr("fkey"),
		ThreadId:        ptr("tid"),
		Origin:          bindings.OriginAgent{Value: "claude"},
		Caller:          ptr("ext-a"),
		DeadlineMs:      deadlineMs,
		TraceId:         "trace",
		IdempotencyKey:  ptr("idem"),
		Params:          []bindings.Tuple2[string, string]{pair("k", "v"), pair("k2", "v2")},
		PendingThreadId: ptr("pt"),
		RetryState:      ptr(`{"a":1}`),
		Consent:         &consent,
		OwnedFolder:     ptr("owned"),
		Cwd:             ptr("/cwd"),
		RetryOf:         ptr("retry"),
	}
}

func minimalContext(origin bindings.Origin) bindings.Context {
	consent := bindings.DeleteConsentKeepWorkAtRisk
	return bindings.Context{
		Origin:  origin,
		Params:  []bindings.Tuple2[string, string]{},
		Consent: &consent,
	}
}

func AllContexts() []bindings.Context {
	return []bindings.Context{
		FullContext(),
		minimalContext(bindings.OriginUser{}),
		minimalContext(bindings.OriginEvent{Value: "ev"}),
		minimalContext(bindings.OriginPage{Value: "pg"}),
	}
}
