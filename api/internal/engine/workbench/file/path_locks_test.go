package file_test

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

func TestEngine_OnlyOneOfTwoWritesFromOneVersionLands(
	t *testing.T,
) {
	root := t.TempDir()
	engine, _ := newEngine(t)
	base, err := engine.WriteContent(root, "a.txt", "one", "", "")
	require.NoError(t, err)

	var writes sync.WaitGroup
	refused := make(chan error, 2)
	for _, text := range []string{"left", "right"} {
		writes.Add(1)
		go func() {
			defer writes.Done()
			_, err := engine.WriteContent(root, "a.txt", text, "", base)
			refused <- err
		}()
	}
	writes.Wait()

	first, second := <-refused, <-refused
	assert.ElementsMatch(t, []bool{true, false}, []bool{first == nil, second == nil})
	require.ErrorIs(t, errorOf(first, second), file.ErrDocumentChanged)
}

func errorOf(
	first error,
	second error,
) error {
	if first != nil {
		return first
	}
	return second
}
