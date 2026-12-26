package subject_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func TestKeyString(t *testing.T) {
	tests := []struct {
		name string
		key  subject.Key
		want string
	}{
		{
			"folder badge",
			subject.Key{Owner: "git", Space: "s1", Target: subject.Target{Kind: subject.TargetFolder, ID: "f1"}, Surface: "row.badges"},
			"git/s1/folder/f1/row.badges",
		},
		{
			"empty key",
			subject.Key{},
			"////",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.key.String())
		})
	}
}
