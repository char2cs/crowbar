package checkout

import (
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/extensions/git/internal/checkout/record"
	"github.com/char2cs/crowbar/extensions/git/internal/checkout/request"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/locate"
	listed "github.com/char2cs/crowbar/extensions/git/internal/hosting/record"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const (
	noRepository  = "No repository of this Space holds %s."
	notAbsolute   = "give the full path of a directory"
	commonGitDir  = "--git-common-dir"
	absolutePaths = "--path-format=absolute"
)

func (c *checkout) list(
	space string,
	_ struct{},
) (
	list listed.List[record.Repository],
	err error,
) {
	all, err := c.deps.Finder.All(space)
	if err != nil {
		return list, err
	}
	list = listed.List[record.Repository]{Items: []record.Repository{}, Complete: true}
	for _, found := range all {
		list.Items = append(list.Items, c.described(found))
	}
	return list, nil
}

func (c *checkout) described(found locate.Repository) record.Repository {
	return record.Repository{Repository: found.Slug, Path: found.Root, Branch: c.deps.Defaults.DefaultBranch(found.Root)}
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
