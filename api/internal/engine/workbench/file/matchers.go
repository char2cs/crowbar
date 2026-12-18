package file

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/ignore"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/registry"
)

type Matchers func(
	sources []folder.IgnoreSource,
) folder.Matcher

func NewMatchers() Matchers {
	return func(sources []folder.IgnoreSource) folder.Matcher {
		return ignore.New(sources)
	}
}

func (m Matchers) Build(
	sources []folder.IgnoreSource,
) folder.Matcher {
	return m(sources)
}

func ignoreSkip(
	root string,
	patterns []string,
) registry.Matcher {
	return ignore.New([]ignore.Source{{Base: root, Lines: patterns}})
}
