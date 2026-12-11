package folder

import "context"

type ExtensionIcons struct {
	repo *Repository
}

func NewExtensionIcons(
	repo *Repository,
) *ExtensionIcons {
	return &ExtensionIcons{repo: repo}
}

func (e *ExtensionIcons) PutIcon(
	_ context.Context,
	image []byte,
) (
	string,
	error,
) {
	return e.repo.StoreIcon(image)
}
