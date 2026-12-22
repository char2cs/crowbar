package check

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/allowlist"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/contrastrule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/crossrule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/folderrule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/layerrule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/nogitrule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/planrule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/treerule"
)

const (
	goCheck          = "go"
	commentsCheck    = "comments"
	treeCheck        = "tree"
	layersCheck      = "layers"
	noGitCheck       = "nogit"
	crossFolderCheck = "crossfolder"
	foldersCheck     = "folders"
	planCheck        = "plan"
	contrastCheck    = "contrast"
)

var ErrUnknownCheck = errors.New("unknown check")

func Run(
	name string,
	options Options,
	roots []string,
) (
	findings []finding.Finding,
	err error,
) {
	findings, err = dispatch(name, options, roots)
	if err != nil {
		return nil, fmt.Errorf("check %q: %w", name, err)
	}
	return findings, nil
}

func dispatch(
	name string,
	options Options,
	roots []string,
) (
	findings []finding.Finding,
	err error,
) {
	switch name {
	case goCheck:
		return runGo(roots)
	case commentsCheck:
		return runComments(roots)
	case treeCheck:
		return runTree(options, roots)
	case layersCheck:
		return layerrule.Run(roots)
	case noGitCheck:
		return runNoGit(options, roots)
	case crossFolderCheck:
		return crossrule.Run(roots)
	case foldersCheck:
		return folderrule.Run(roots)
	case planCheck:
		return planrule.Run(roots)
	case contrastCheck:
		return contrastrule.Run(roots)
	}
	return nil, ErrUnknownCheck
}

func runGo(roots []string) (
	findings []finding.Finding,
	err error,
) {
	packages, err := source.Load(roots)
	if err != nil {
		return nil, fmt.Errorf("load: %w", err)
	}
	findings, err = gorule.Run(packages)
	if err != nil {
		return nil, fmt.Errorf("go rules: %w", err)
	}
	return findings, nil
}

func runTree(
	options Options,
	roots []string,
) (
	findings []finding.Finding,
	err error,
) {
	if options.Complete {
		return treerule.RunComplete(roots)
	}
	return treerule.Run(roots)
}

func runNoGit(
	options Options,
	roots []string,
) (
	findings []finding.Finding,
	err error,
) {
	allowed, err := allowlist.Load(options.Allowlist)
	if err != nil {
		return nil, err
	}
	return nogitrule.Run(roots, allowed)
}
