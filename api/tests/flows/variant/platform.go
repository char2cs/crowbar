package variant

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/registry"
)

const (
	goosLinux  = "linux"
	goosDarwin = "darwin"
)

func PlatformOf(
	goos string,
) (
	platform registry.Platform,
	err error,
) {
	switch goos {
	case goosLinux:
		return registry.PlatformLinux, nil
	case goosDarwin:
		return registry.PlatformMacOS, nil
	default:
		return "", fmt.Errorf("platform of %q: %w", goos, registry.ErrUnknownPlatform)
	}
}
