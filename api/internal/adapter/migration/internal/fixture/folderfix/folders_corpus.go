package folderfix

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
)

type FoldersCorpus struct {
	Home    snapshot.Home
	Chats   RecordedChats
	Live    string
	Missing string
	Icon    []byte
}
