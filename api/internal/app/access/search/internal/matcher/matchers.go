package matcher

import "github.com/char2cs/crowbar/api/internal/domain/folder/ignore"

type Matchers interface {
	Build(sources []ignore.Source) ignore.Matcher
}
