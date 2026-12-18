package playbook_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
)

func TestPostNamesTheAction(t *testing.T) {
	step := playbook.Post("space.list")
	require.NotNil(t, step.Post)
	require.Equal(t, "space.list", step.Post.Action)
}
