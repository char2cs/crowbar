package storageport

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/storage"
)

type StoragePorts struct {
	Entries storage.EntryReader
	Writes  storage.EntryWriter
	Batches storage.BatchWriter
	Blobs   storage.BlobReader
	Puts    storage.BlobWriter
	Usage   StorageUsage
	Commits storage.Committer
}
