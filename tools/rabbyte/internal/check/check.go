package check

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	goCheck       = "go"
	commentsCheck = "comments"
)

var ErrUnknownCheck = errors.New("unknown check")

func Run(
	name string,
	roots []string,
) (
	findings []finding.Finding,
	err error,
) {
	switch name {
	case goCheck:
		findings, err = runGo(roots)
	case commentsCheck:
		findings, err = runComments(roots)
	default:
		return nil, fmt.Errorf("check %q: %w", name, ErrUnknownCheck)
	}
	if err != nil {
		return nil, fmt.Errorf("check %q: %w", name, err)
	}
	return findings, nil
}

func runGo(roots []string) (
	findings []finding.Finding,
	err error,
) {
	packages, err := source.Load(roots)
	if err != nil {
		return nil, fmt.Errorf("load: %w", err)
	}
	return gorule.Run(packages), nil
}
