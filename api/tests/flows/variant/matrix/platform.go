package matrix

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/registry/result"
)

const (
	goosLinux  = "linux"
	goosDarwin = "darwin"
)

func PlatformOf(
	goos string,
) (
	platform result.Platform,
	err error,
) {
	switch goos {
	case goosLinux:
		return result.PlatformLinux, nil
	case goosDarwin:
		return result.PlatformMacOS, nil
	default:
		return "", fmt.Errorf("platform of %q: %w", goos, result.ErrUnknownPlatform)
	}
}
