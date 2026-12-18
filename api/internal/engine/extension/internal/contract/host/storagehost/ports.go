package storagehost

import "github.com/char2cs/crowbar/api/internal/engine/extension/port"

type Ports struct {
	Entries port.EntryReader
	Writes  port.EntryWriter
	Batches port.BatchWriter
	Blobs   port.BlobReader
	Puts    port.BlobWriter
	Usage   Usage
}
