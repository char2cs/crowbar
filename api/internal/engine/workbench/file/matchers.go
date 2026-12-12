package file

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/tree"
)

type Matchers func(
	sources []folder.IgnoreSource,
) folder.Matcher

func NewMatchers() Matchers {
	return func(sources []folder.IgnoreSource) folder.Matcher {
		return tree.NewIgnoreMatcher(sources)
	}
}

func (m Matchers) Build(
	sources []folder.IgnoreSource,
) folder.Matcher {
	return m(sources)
}
