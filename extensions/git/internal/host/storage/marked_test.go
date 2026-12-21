package storage_test

import (
	"testing"

	domainfault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	storagefake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/storage"
	domainstorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
)

func TestNewMarkedRecordsAndListsBadgedPaths(t *testing.T) {
	marked := storage.NewMarked(storagefake.TableOf(domainstorage.NewStorage(domainfault.NewFaults())))
	requireNoError(t, marked.Record("f1", []string{"a.go"}))
	paths, err := marked.Badged("f1")
	requireNoError(t, err)
	requireEqual(t, paths, []string{"a.go"})
}
