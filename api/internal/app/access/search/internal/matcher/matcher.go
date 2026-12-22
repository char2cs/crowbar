package matcher

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/search"
)

func New(
	matchers Builder,
	root string,
	sources []ignore.Source,
) workbench.Skipper {
	return skipper{matcher: matchers.Build(relevant(root, sources))}
}
