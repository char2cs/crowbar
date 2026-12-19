package icon

import "context"

type IconChanger interface {
	ChangeIcon(
		ctx context.Context,
		space string,
		id string,
		choice IconChoice,
	) error
}

func New(
	folders IconFolders,
	extensions IconExtensions,
) IconChanger {
	return &iconService{folders: folders, extensions: extensions}
}
