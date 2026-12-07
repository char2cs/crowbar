package folder_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestParseTitleFrom(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want folder.TitleFrom
	}{
		{"thread", "thread", folder.TitleFromThread},
		{"label", "label", folder.TitleFromLabel},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := folder.ParseTitleFrom(tc.raw)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestParseTitleFrom_Invalid(t *testing.T) {
	for _, raw := range []string{"", "Thread", "name"} {
		t.Run(raw, func(t *testing.T) {
			_, err := folder.ParseTitleFrom(raw)
			requireCode(t, problem.InvalidArgument, err)
		})
	}
}
