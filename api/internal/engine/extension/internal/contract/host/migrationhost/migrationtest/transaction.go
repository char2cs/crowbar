package migrationtest

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost/storagetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func SeededStorage() *storagetest.MemoryStorage {
	memory := storagetest.NewMemoryStorage()
	memory.Entries["kept"] = model.Entry{Value: []byte("original"), Revision: 1}
	memory.Entries["gone"] = model.Entry{Value: []byte("bye"), Revision: 2}
	memory.Blobs["icon"] = []byte("old icon")
	memory.Blobs["old"] = []byte("legacy")
	return memory
}
