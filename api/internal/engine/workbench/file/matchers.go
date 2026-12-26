package file

import (
	domainignore "github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/ignore"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/registry"
)

type Matchers func(
	sources []domainignore.Source,
) domainignore.Matcher

func NewMatchers() Matchers {
	return func(sources []domainignore.Source) domainignore.Matcher {
		return ignore.New(sources)
	}
}

func (m Matchers) Build(
	sources []domainignore.Source,
) domainignore.Matcher {
	return m(sources)
}

func ignoreSkip(
	root string,
	patterns []string,
) registry.Matcher {
	return ignore.New([]ignore.Source{{Base: root, Lines: patterns}})
}
