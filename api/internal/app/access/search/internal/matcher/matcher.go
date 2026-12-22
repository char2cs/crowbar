package matcher

import "github.com/char2cs/crowbar/api/internal/domain/folder/ignore"

func New(
	matchers Matchers,
	root string,
	sources []ignore.Source,
) skipper {
	return skipper{matcher: matchers.Build(relevant(root, sources))}
}
