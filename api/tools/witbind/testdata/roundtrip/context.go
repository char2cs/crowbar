//go:build roundtrip

package roundtrip

import (
	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

const deadlineMs = uint64(1)<<40 | 123

func FullContext() rttypes.Context {
	consent := rttypes.DeleteConsentDiscardWorkAtRisk
	return rttypes.Context{
		HostId:          "host-1",
		SpaceId:         "space-1",
		SpaceRoot:       "/root",
		FolderId:        ptr("fid"),
		FolderKey:       ptr("fkey"),
		ThreadId:        ptr("tid"),
		Origin:          rttypes.OriginAgent{Value: "claude"},
		Caller:          ptr("ext-a"),
		DeadlineMs:      deadlineMs,
		TraceId:         "trace",
		IdempotencyKey:  ptr("idem"),
		Params:          []rtabi.Tuple2[string, string]{pair("k", "v"), pair("k2", "v2")},
		PendingThreadId: ptr("pt"),
		RetryState:      ptr(`{"a":1}`),
		Consent:         &consent,
		OwnedFolder:     ptr("owned"),
		Cwd:             ptr("/cwd"),
		RetryOf:         ptr("retry"),
	}
}

func minimalContext(origin rttypes.Origin) rttypes.Context {
	consent := rttypes.DeleteConsentKeepWorkAtRisk
	return rttypes.Context{
		Origin:  origin,
		Params:  []rtabi.Tuple2[string, string]{},
		Consent: &consent,
	}
}

func AllContexts() []rttypes.Context {
	return []rttypes.Context{
		FullContext(),
		minimalContext(rttypes.OriginUser{}),
		minimalContext(rttypes.OriginEvent{Value: "ev"}),
		minimalContext(rttypes.OriginPage{Value: "pg"}),
	}
}
