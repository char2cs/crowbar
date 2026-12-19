package file

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/tree"
)

type Matchers func(
	sources []ignore.Source,
) ignore.Matcher

func NewMatchers() Matchers {
	return func(sources []ignore.Source) ignore.Matcher {
		return tree.NewIgnoreMatcher(sources)
	}
}

func (m Matchers) Build(
	sources []ignore.Source,
) ignore.Matcher {
	return m(sources)
}
