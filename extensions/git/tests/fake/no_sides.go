package fake

import source "github.com/char2cs/crowbar/extensions/git/internal/side/source"

type NoSides struct{}

func (NoSides) Opened() func(path string) (
	texts source.Texts,
	err error,
) {
	return func(string) (
		texts source.Texts,
		err error,
	) {
		return source.Texts{}, nil
	}
}
