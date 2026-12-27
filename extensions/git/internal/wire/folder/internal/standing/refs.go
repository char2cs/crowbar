package standing

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/repo"
)

const (
	forEachRef = "for-each-ref"
	tipFormat  = "--format=%(objectname) %(refname)"
)

type Refs struct {
	runner repo.Runner
}

func NewRefs(runner repo.Runner) Refs {
	return Refs{runner: runner}
}

func (r Refs) Tips(
	root string,
	refs []string,
) (
	commits map[string]string,
	err error,
) {
	commits = map[string]string{}
	if len(refs) == 0 {
		return commits, nil
	}
	out, err := r.runner.Run(root, append([]string{forEachRef, tipFormat}, refs...)...)
	if err != nil {
		return nil, err
	}
	if err = cli.RequireSuccess(forEachRef, out); err != nil {
		return nil, err
	}
	for line := range strings.SplitSeq(out.Stdout, "\n") {
		if commit, ref, found := strings.Cut(line, " "); found {
			commits[ref] = commit
		}
	}
	return commits, nil
}
