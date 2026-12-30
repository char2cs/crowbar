package extension

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExtensionFolders_WiresEveryFolderPort(t *testing.T) {
	built := openSteps(t, testEnv(t), beforeExtension()).Layers

	ports := extensionFolders(built)

	assert.NotNil(t, ports.Lister)
	assert.NotNil(t, ports.Writer)
	assert.NotNil(t, ports.Options)
	assert.NotNil(t, ports.Subtree)
	assert.NotNil(t, ports.Allocator)
	assert.NotNil(t, ports.Allocated)
}
