package checkout

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/checkout/record"
	"github.com/char2cs/crowbar/extensions/git/internal/checkout/request"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/locate"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const (
	originHead     = "refs/remotes/origin/HEAD"
	symrefMark     = "ref: "
	fallbackBranch = "main"
	noRepository   = "No repository of this Space holds %s."
	notAbsolute    = "give the full path of a directory"
	commonGitDir   = "--git-common-dir"
	absolutePaths  = "--path-format=absolute"
)

func (c *checkout) list(
	space string,
	_ struct{},
) (
	repositories []record.Repository,
	err error,
) {
	all, err := c.deps.Finder.All(space)
	if err != nil {
		return nil, err
	}
	repositories = []record.Repository{}
	for _, found := range all {
		repositories = append(repositories, c.described(found))
	}
	return repositories, nil
}

func (c *checkout) described(found locate.Repository) record.Repository {
	return record.Repository{Repository: found.Name, Path: found.Root, Branch: c.mainBranch(found.Root)}
}

func (c *checkout) which(
	space string,
	asked request.Path,
) (
	repository record.Repository,
	err error,
) {
	if !filepath.IsAbs(asked.Path) {
		return repository, problem.Invalid(notAbsolute)
	}
	absent := problem.Error{Kind: problem.KindNotFound, Message: fmt.Sprintf(noRepository, asked.Path)}
	common, err := c.git(asked.Path, "rev-parse", absolutePaths, commonGitDir)
	if err != nil {
		return repository, absent
	}
	all, err := c.deps.Finder.All(space)
	if err != nil {
		return repository, err
	}
	for _, found := range all {
		if c.sharing(found.Root, common) {
			return c.described(found), nil
		}
	}
	return repository, absent
}

func (c *checkout) sharing(
	root string,
	common string,
) bool {
	held, err := c.git(root, "rev-parse", absolutePaths, commonGitDir)
	return err == nil && held == common
}

func (c *checkout) mainBranch(root string) string {
	for _, ask := range []func(string) string{c.recorded, c.served, c.usual, c.standingOn} {
		if branch := ask(root); branch != "" {
			return branch
		}
	}
	return fallbackBranch
}

func (c *checkout) isMain(
	root string,
	branch string,
) bool {
	return branch == c.mainBranch(root) || branch == c.served(root)
}

func (c *checkout) recorded(root string) string {
	ref, err := c.git(root, "symbolic-ref", "--quiet", originHead)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(ref, trackingRef)
}

func (c *checkout) served(root string) string {
	listed, err := c.git(root, "ls-remote", "--symref", "origin", "HEAD")
	if err != nil {
		return ""
	}
	first, _, _ := strings.Cut(listed, "\t")
	branch, found := strings.CutPrefix(first, symrefMark+localRef)
	if !found {
		return ""
	}
	return branch
}

func (c *checkout) usual(root string) string {
	for _, name := range []string{fallbackBranch, "develop", "master"} {
		if held, err := c.holds(root, "rev-parse", "--verify", "--quiet", localRef+name); err == nil && held {
			return name
		}
	}
	return ""
}

func (c *checkout) standingOn(root string) string {
	ref, err := c.git(root, "symbolic-ref", "--quiet", "HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(ref, localRef)
}
