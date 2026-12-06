package check

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const goCheck = "go"

var ErrUnknownCheck = errors.New("unknown check")

func Run(
	name string,
	roots []string,
) (
	findings []finding.Finding,
	err error,
) {
	if name != goCheck {
		return nil, fmt.Errorf("check %q: %w", name, ErrUnknownCheck)
	}
	packages, err := source.Load(roots)
	if err != nil {
		return nil, fmt.Errorf("check %q: load: %w", name, err)
	}
	return gorule.Run(packages), nil
}
