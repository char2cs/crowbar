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
	twoHosts     = "%s is both %s here. Write it with its host."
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
	return named(repositories), nil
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
	repository.Host = pull.HostFromURL(remote)
	return repository
}

func (r Repository) hosted() string {
	return r.Host + "/" + r.Slug
}

func named(repositories []Repository) []Repository {
	for index, found := range repositories {
		repositories[index].Name = found.Slug
		if len(hostsOf(repositories, found.Slug)) > 1 {
			repositories[index].Name = found.hosted()
		}
	}
	return repositories
}

func hostsOf(
	repositories []Repository,
	slug string,
) (
	hosted []string,
) {
	for _, found := range repositories {
		known := !strings.EqualFold(found.Slug, slug) || slices.Contains(hosted, found.hosted())
		if !known {
			hosted = append(hosted, found.hosted())
		}
	}
	return hosted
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
	hosted := hostsOf(all, name)
	if len(hosted) > 1 {
		return Repository{}, problem.Invalid(fmt.Sprintf(twoHosts, name, strings.Join(hosted, " and ")))
	}
	index := slices.IndexFunc(all, func(candidate Repository) bool {
		return strings.EqualFold(candidate.Slug, name) || strings.EqualFold(candidate.hosted(), name)
	})
	if index < 0 {
		return Repository{}, problem.Error{Kind: problem.KindNotFound, Message: fmt.Sprintf(notHere, name)}
	}
	return all[index], nil
}
