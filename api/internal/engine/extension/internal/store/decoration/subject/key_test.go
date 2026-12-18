package subject_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/decorationtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func TestKeyString(t *testing.T) {
	key := decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFile, "/a", "row.badges")

	require.Equal(t, "git/space-1/file//a/row.badges", key.String())
}
