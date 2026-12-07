package migration

import "context"

type FolderThreadMinter interface {
	MintThread(ctx context.Context, thread FolderThread) error
}
