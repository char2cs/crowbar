//go:build tinygo

package importset

import (
	witstorage "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
)

func storageImports() storage.Imports {
	return storage.Imports{
		Get:    witstorage.Get,
		Set:    witstorage.Set,
		Delete: witstorage.Delete,
		List:   witstorage.List,
	}
}
