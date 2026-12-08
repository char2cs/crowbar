package contract

import "github.com/char2cs/crowbar/api/internal/engine/extension/port"

type StoragePorts struct {
	Entries port.EntryReader
	Writes  port.EntryWriter
	Batches port.BatchWriter
	Blobs   port.BlobReader
	Puts    port.BlobWriter
	Usage   StorageUsage
}
