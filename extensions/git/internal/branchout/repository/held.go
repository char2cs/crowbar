package repository

import (
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/record"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	NotInRepository = "this thread is not in a repository"

	unknownRepository   = "that repository is not in this space"
	severalRepositories = "this thread is not in a repository, and this space has several: %s. Move the thread into one of them first"
	labelSeparator      = ", "
)

type Held []Repository

func Of(
	specs []record.Spec,
	keys owner.Keys,
) (held Held) {
	held = Held{}
	for _, spec := range specs {
		found, owned := keys.Parse(spec.Key)
		if owned && found.Kind == owner.KindRepo {
			held = append(held, Repository{Key: spec.Key, Label: spec.Style.Label, Root: found.Root})
		}
	}
	return held
}

func (h Held) Pick(requested string) (
	picked Repository,
	err error,
) {
	if requested != "" {
		return h.named(requested)
	}
	if len(h) == 0 {
		return Repository{}, problem.Refused(NotInRepository)
	}
	if len(h) > 1 {
		return Repository{}, problem.Refused(fmt.Sprintf(severalRepositories, h.labels()))
	}
	return h[0], nil
}

func (h Held) named(key string) (
	picked Repository,
	err error,
) {
	index := slices.IndexFunc(h, func(candidate Repository) bool {
		return candidate.Key == key
	})
	if index < 0 {
		return Repository{}, problem.Refused(unknownRepository)
	}
	return h[index], nil
}

func (h Held) labels() string {
	labels := make([]string, 0, len(h))
	for _, candidate := range h {
		labels = append(labels, candidate.Label)
	}
	return strings.Join(labels, labelSeparator)
}
