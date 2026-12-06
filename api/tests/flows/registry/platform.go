package registry

import (
	"errors"
	"fmt"
	"slices"
)

var ErrUnknownPlatform = errors.New("registry: unknown platform")

type Platform string

const (
	PlatformLinux Platform = "linux"
	PlatformMacOS Platform = "macos"
)

func Platforms() []Platform {
	return []Platform{PlatformLinux, PlatformMacOS}
}

func (p Platform) Validate() error {
	if slices.Contains(Platforms(), p) {
		return nil
	}
	return fmt.Errorf("validate platform: %q: %w", string(p), ErrUnknownPlatform)
}
