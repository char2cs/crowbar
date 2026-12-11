package extension_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/extension"
)

func TestNewRejectsARelativeInstallPath(t *testing.T) {
	t.Parallel()
	life := &fakeLife{}
	installs, _, _ := extension.New(life, life, life, fakeReads{})

	_, err := installs.Install(context.Background(), "relative/path")

	require.ErrorIs(t, err, extension.ErrPathNotAbsolute)
	assert.Empty(t, life.steps)
}
