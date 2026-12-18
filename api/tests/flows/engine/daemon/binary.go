package daemon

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
	Path      string
	Readiness Readiness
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
	return locateDevelop(lookup, envDevelopDev)
}

func LocateDevelopRelease(
	lookup func(string) string,
) (
	binary Binary,
	err error,
) {
	return locateDevelop(lookup, envDevelopRelease)
}

func locateDevelop(
	lookup func(string) string,
	name string,
) (
	binary Binary,
	err error,
) {
	binary, err = locate(lookup, name)
	binary.Readiness = ReadyHealth
	return binary, err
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
