//go:build roundtrip

package roundtrip

import (
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

const conflictRevision = uint64(1)<<40 | 7

func ErrorIDs() []string {
	return []string{
		"denied-refused",
		"denied-needs-approval",
		"unavailable",
		"invalid",
		"not-found",
		"conflict",
		"timeout",
		"cancelled",
		"failed",
		"full",
	}
}

func ErrorFor(
	id string,
) (
	rttypes.Error,
	bool,
) {
	errs := map[string]rttypes.Error{
		"denied-refused":        rttypes.ErrorDenied{Value: rttypes.DenialRefused{Value: "no"}},
		"denied-needs-approval": rttypes.ErrorDenied{Value: rttypes.DenialNeedsApproval{Value: "fs"}},
		"unavailable":           rttypes.ErrorUnavailable{Value: "u"},
		"invalid":               rttypes.ErrorInvalid{Value: "i"},
		"not-found":             rttypes.ErrorNotFound{Value: "n"},
		"conflict":              rttypes.ErrorConflict{Value: conflictRevision},
		"timeout":               rttypes.ErrorTimeout{},
		"cancelled":             rttypes.ErrorCancelled{},
		"failed":                rttypes.ErrorFailed{Value: "f"},
		"full":                  rttypes.ErrorFull{},
	}
	err, found := errs[id]
	return err, found
}
