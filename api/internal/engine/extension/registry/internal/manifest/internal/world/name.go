package world

import (
	"strings"
)

const (
	SupportedManifest = 1
	Name              = "crowbar:extension/extension"
	Separator         = "@"
	supportedMajor    = 1
)

func Supported() Version {
	return Version{major: supportedMajor}
}

func Declared(world string) (
	declared Version,
	ok bool,
) {
	name, text, found := strings.Cut(world, Separator)
	if !found || name != Name {
		return Version{}, false
	}
	return ParseVersion(text)
}
