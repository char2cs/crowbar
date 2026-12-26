package foldercorpus

import (
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
)

type FoldersCorpus struct {
	Home    snapshot.Home
	Chats   RecordedChats
	Live    string
	Missing string
	Icon    []byte
}
