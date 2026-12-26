package matcher

import "github.com/char2cs/crowbar/api/internal/domain/folder/ignore"

type Builder interface {
	Build(sources []ignore.Source) ignore.Matcher
}
