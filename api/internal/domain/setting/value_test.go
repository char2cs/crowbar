package setting_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
)

type check struct {
	name string
	kind setting.Type
	raw  string
}

func TestValueCheck(t *testing.T) {
	tests := []check{
		{"boolean true", setting.TypeBoolean, "true"},
		{"boolean false", setting.TypeBoolean, "false"},
		{"number int", setting.TypeNumber, "12"},
		{"number float", setting.TypeNumber, "-1.5"},
		{"string empty", setting.TypeString, ""},
		{"string any", setting.TypeString, "anything"},
		{"path", setting.TypePath, "/home/user/x"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, setting.Value{Key: "git.x", Raw: tc.raw}.Check(tc.kind))
		})
	}
}

func TestValueCheck_Invalid(t *testing.T) {
	tests := []check{
		{"boolean junk", setting.TypeBoolean, "yes please"},
		{"boolean empty", setting.TypeBoolean, ""},
		{"number junk", setting.TypeNumber, "twelve"},
		{"path empty", setting.TypePath, ""},
		{"path nul", setting.TypePath, "a\x00b"},
		{"unknown type", setting.Type("bytes"), "x"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := setting.Value{Key: "git.x", Raw: tc.raw}.Check(tc.kind)
			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
		})
	}
}

func TestValueDecode(t *testing.T) {
	flag, err := setting.Value{Key: "git.x", Raw: "true"}.Bool()
	require.NoError(t, err)
	assert.True(t, flag)

	number, err := setting.Value{Key: "git.x", Raw: "2.5"}.Number()
	require.NoError(t, err)
	assert.InDelta(t, 2.5, number, 0)

	path, err := setting.Value{Key: "git.x", Raw: "/tmp/a"}.Path()
	require.NoError(t, err)
	assert.Equal(t, "/tmp/a", path)

	assert.Equal(t, "raw", setting.Value{Key: "git.x", Space: "s1", Raw: "raw"}.String())
}
