package permission_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/permission"

	"github.com/stretchr/testify/assert"
)

func TestPermissionLevels(t *testing.T) {
	assert.Equal(t, []string{"guarded", "trusted", "full-auto"}, permission.PermissionLevels())
}

func TestDefault_TableName(t *testing.T) {
	assert.Equal(t, "agent_permission_defaults", permission.PermissionDefault{}.TableName())
}
