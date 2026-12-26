package notice_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
)

func TestSecretsRemainSaysWhatToDeleteWithoutClaimingAnythingWasSaved(
	t *testing.T,
) {
	err := notice.SecretsRemain{Extension: "flow", Entry: "entry.flow"}
	said := "flow was removed. Passwords or keys it saved may still be in the system keyring, " +
		"because it could not be opened. Unlock it and delete the entries starting entry.flow"

	assert.Equal(t, said, err.Error())
}
