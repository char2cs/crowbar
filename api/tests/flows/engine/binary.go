package engine

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

const envBinary = "CROWBAR_FLOWS_BIN"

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
	path := strings.TrimSpace(lookup(envBinary))
	if path == "" {
		return Binary{}, fmt.Errorf("locate binary: set %s: %w", envBinary, ErrNoBinary)
	}
	if _, err = os.Stat(path); err != nil {
		return Binary{}, fmt.Errorf("locate binary: %w", err)
	}
	return Binary{Path: path}, nil
}
