package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestThreadStage_CreatingAThreadPlacesItWhereItsFolderIs(t *testing.T) {
	w := newWorld(t)

	record := w.create(t, "t1")

	assert.Equal(t, folderDir, record.Cwd)
	assert.Equal(t, "t1", record.ID)
}
