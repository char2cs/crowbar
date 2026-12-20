//go:build roundtrip

package fixture

import (
	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/verify"
)

const deadlineMs = uint64(1)<<40 | 123

const FolderRevision = uint64(1) << 40

func FullContext() rttypes.Context {
	consent := rttypes.DeleteConsentDiscardWorkAtRisk
	return rttypes.Context{
		HostId:          "host-1",
		SpaceId:         "space-1",
		SpaceRoot:       "/root",
		FolderId:        verify.Ptr("fid"),
		FolderKey:       verify.Ptr("fkey"),
		ThreadId:        verify.Ptr("tid"),
		Origin:          rttypes.OriginAgent{Value: "claude"},
		Caller:          verify.Ptr("ext-a"),
		DeadlineMs:      deadlineMs,
		TraceId:         "trace",
		IdempotencyKey:  verify.Ptr("idem"),
		Params:          []rtabi.Tuple2[string, string]{verify.Pair("k", "v"), verify.Pair("k2", "v2")},
		PendingThreadId: verify.Ptr("pt"),
		RetryState:      verify.Ptr(`{"a":1}`),
		Consent:         &consent,
		OwnedFolder:     verify.Ptr("owned"),
		Cwd:             verify.Ptr("/cwd"),
		RetryOf:         verify.Ptr("retry"),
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
