package planrule

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
)

var ErrNoPlanFile = errors.New("plan: exactly one plan file is required")

func Run(args []string) (
	findings []finding.Finding,
	err error,
) {
	if len(args) != 1 {
		return nil, ErrNoPlanFile
	}
	loaded, err := load(args[0])
	if err != nil {
		return nil, fmt.Errorf("plan: %w", err)
	}
	findings = append(findings, folderFindings(loaded)...)
	findings = append(findings, edgeFindings(args[0], loaded)...)
	findings = append(findings, cycleFindings(args[0], loaded)...)
	return finding.Unique(findings), nil
}
