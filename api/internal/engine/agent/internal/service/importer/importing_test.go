package importer_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/importer"
)

func TestImporting_AFailureNamesTheThread(t *testing.T) {
	failing := importer.New(importer.Deps{Thread: &imports{err: errors.New("disk full")}})

	require.ErrorContains(t, failing.Put(t.Context(), importer.ImportedThread{ID: "old"}), "old")
	require.ErrorContains(t, failing.MintOwner(t.Context(), importer.ImportedOwner{ID: "owner-w1"}), "owner-w1")
}
