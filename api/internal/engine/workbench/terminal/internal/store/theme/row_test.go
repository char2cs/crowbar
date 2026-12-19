package theme

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRow_TableName(t *testing.T) {
	assert.Equal(t, "terminal_theme", Row{}.TableName())
}
