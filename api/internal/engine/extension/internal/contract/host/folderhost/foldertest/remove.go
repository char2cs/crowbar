package foldertest

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func Refused(
	reason string,
) runtime.Error {
	return runtime.ErrorDenied{Value: runtime.DenialRefused{Value: reason}}
}
