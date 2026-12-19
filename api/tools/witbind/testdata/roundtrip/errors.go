//go:build roundtrip

package roundtrip

import (
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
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
	bindings.Error,
	bool,
) {
	errs := map[string]bindings.Error{
		"denied-refused":        bindings.ErrorDenied{Value: bindings.DenialRefused{Value: "no"}},
		"denied-needs-approval": bindings.ErrorDenied{Value: bindings.DenialNeedsApproval{Value: "fs"}},
		"unavailable":           bindings.ErrorUnavailable{Value: "u"},
		"invalid":               bindings.ErrorInvalid{Value: "i"},
		"not-found":             bindings.ErrorNotFound{Value: "n"},
		"conflict":              bindings.ErrorConflict{Value: conflictRevision},
		"timeout":               bindings.ErrorTimeout{},
		"cancelled":             bindings.ErrorCancelled{},
		"failed":                bindings.ErrorFailed{Value: "f"},
		"full":                  bindings.ErrorFull{},
	}
	err, found := errs[id]
	return err, found
}
