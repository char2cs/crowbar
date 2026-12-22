package setting_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/setting"
)

func TestPermissionLevels(t *testing.T) {
	assert.Equal(t, []string{"guarded", "trusted", "full-auto"}, setting.PermissionLevels())
}

func TestPermissionDefault_TableName(t *testing.T) {
	assert.Equal(t, "agent_permission_defaults", setting.PermissionDefault{}.TableName())
}
