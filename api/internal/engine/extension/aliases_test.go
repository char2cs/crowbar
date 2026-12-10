package extension_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

var (
	_ port.BatchWriter                          = batchWriter{}
	_ port.BlobReader                           = blobReader{}
	_ port.BlobWriter                           = blobWriter{}
	_ port.Emitter                              = emitter{}
	_ port.EntryReader                          = entryReader{}
	_ port.EntryWriter                          = entryWriter{}
	_ port.FolderLister                         = folderLister{}
	_ port.FolderWriter                         = folderWriter{}
	_ port.IconStore                            = iconStore{}
	_ port.IgnoreSetter                         = ignoreSetter{}
	_ port.OperationCancel                      = operationCancel{}
	_ port.OperationFinisher                    = operationFinisher{}
	_ port.OperationLease                       = operationLease{}
	_ port.OperationStarter                     = operationStarter{}
	_ port.PathAllocator                        = pathAllocator{}
	_ port.SettingReader                        = settingReader{}
	_ port.SpaceReader                          = spaceReader{}
	_ port.Store[extension.Entry, string]       = store{}
	_ port.StoreTx[extension.Entry, string]     = storeTx{}
	_ port.StoreAtomic[extension.Entry, string] = storeAtomic{}
	_ port.ThreadCreator                        = threadCreator{}
	_ port.ThreadDeleter                        = threadDeleter{}
	_ port.ThreadMover                          = threadMover{}
	_ port.ThreadPoster                         = threadPoster{}
	_ port.ThreadReader                         = threadReader{}
)

func TestAliasesAreIdenticalToModelTypes(t *testing.T) {
	tests := []struct {
		name string
		got  any
		want any
	}{
		{"entry", extension.Entry{}, model.Entry{}},
		{"storage op", extension.StorageOp{}, model.StorageOp{}},
		{"storage op kind", extension.StorageOpKind(""), model.StorageOpKind("")},
		{"folder spec", extension.FolderSpec{}, model.FolderSpec{}},
		{"folder key", extension.FolderKey(""), model.FolderKey("")},
		{"origin", extension.Origin{}, model.Origin{}},
		{"thread spec", extension.ThreadSpec{}, model.ThreadSpec{}},
		{"thread info", extension.ThreadInfo{}, model.ThreadInfo{}},
		{"thread state", extension.ThreadState(""), model.ThreadState("")},
		{"turn info", extension.TurnInfo{}, model.TurnInfo{}},
		{"turn status", extension.TurnStatus(""), model.TurnStatus("")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.IsType(t, tt.want, tt.got)
		})
	}
}
