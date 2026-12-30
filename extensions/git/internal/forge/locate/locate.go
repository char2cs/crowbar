package locate

import (
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const (
	nothingAsked = "which repository? Give it as owner/name"
	notHere      = "No repository of this Space is %s."
)

type locate struct {
	folders Folders
	git     Git
}

func New(
	folders Folders,
	git Git,
) Finder {
	return &locate{folders: folders, git: git}
}

func (f *locate) All(space string) (
	repositories []Repository,
	err error,
) {
	entries, err := f.folders.List(space)
	if err != nil {
		return nil, fmt.Errorf("locate: list folders: %w", err)
	}
	for _, entry := range entries {
		repositories, err = f.add(repositories, entry.Spec.Key)
		if err != nil {
			return nil, err
		}
	}
	return repositories, nil
}

func (f *locate) add(
	repositories []Repository,
	key string,
) (
	grown []Repository,
	err error,
) {
	held, found := owner.ParseKey(key)
	if !found || held.Kind != owner.KindRepo {
		return repositories, nil
	}
	result, err := f.git.Run(held.Root, "remote", "get-url", "origin")
	if err != nil {
		return nil, fmt.Errorf("locate: remote of %s: %w", held.Root, err)
	}
	return append(repositories, described(held.Root, result)), nil
}

func described(
	root string,
	result cli.Result,
) (
	repository Repository,
) {
	repository = Repository{Root: root, Kind: kind.None}
	if result.ExitCode != 0 {
		return repository
	}
	remote := strings.TrimSpace(result.Stdout)
	slug, err := pull.SlugFromURL(remote)
	if err != nil {
		return repository
	}
	repository.Slug, repository.Kind = slug, kind.Of(remote)
	return repository
}

func (f *locate) Named(
	space string,
	name string,
) (
	repository Repository,
	err error,
) {
	if name == "" {
		return Repository{}, problem.Invalid(nothingAsked)
	}
	all, err := f.All(space)
	if err != nil {
		return Repository{}, err
	}
	index := slices.IndexFunc(all, func(candidate Repository) bool {
		return strings.EqualFold(candidate.Slug, name)
	})
	if index < 0 {
		return Repository{}, problem.Error{Kind: problem.KindNotFound, Message: fmt.Sprintf(notHere, name)}
	}
	return all[index], nil
}
