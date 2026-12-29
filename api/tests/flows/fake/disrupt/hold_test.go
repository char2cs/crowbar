package disrupt_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/disrupt"

	"github.com/stretchr/testify/require"
)

func TestHoldValidate(t *testing.T) {
	require.NoError(t, disrupt.Hold{Until: "then say bye"}.Validate())
	require.ErrorIs(t, disrupt.Hold{}.Validate(), contract.ErrMissingField)
}
