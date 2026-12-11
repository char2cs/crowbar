package engine

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

const (
	envBinary         = "CROWBAR_FLOWS_BIN"
	envDevelopDev     = "CROWBAR_FLOWS_DEVELOP_DEV"
	envDevelopRelease = "CROWBAR_FLOWS_DEVELOP_RELEASE"
)

var ErrNoBinary = errors.New("engine: no crowbar binary configured")

type Binary struct {
	Path string
}

func LocateBinary(
	lookup func(string) string,
) (
	binary Binary,
	err error,
) {
	return locate(lookup, envBinary)
}

func LocateDevelopDev(
	lookup func(string) string,
) (
	binary Binary,
	err error,
) {
	return locate(lookup, envDevelopDev)
}

func LocateDevelopRelease(
	lookup func(string) string,
) (
	binary Binary,
	err error,
) {
	return locate(lookup, envDevelopRelease)
}

func locate(
	lookup func(string) string,
	name string,
) (
	binary Binary,
	err error,
) {
	path := strings.TrimSpace(lookup(name))
	if path == "" {
		return Binary{}, fmt.Errorf("locate binary: set %s: %w", name, ErrNoBinary)
	}
	if _, err = os.Stat(path); err != nil {
		return Binary{}, fmt.Errorf("locate binary: %w", err)
	}
	return Binary{Path: path}, nil
}
