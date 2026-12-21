package settingdeclaration_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/settingdeclaration"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

func TestFind(t *testing.T) {
	t.Parallel()
	decls := []settingdeclaration.Declaration{{Key: "git.a"}, {Key: "git.b", Fallback: "x"}}
	tests := []struct {
		name  string
		key   string
		want  settingdeclaration.Declaration
		found bool
	}{
		{name: "declared", key: "git.b", want: decls[1], found: true},
		{name: "undeclared", key: "git.c"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, found := settingdeclaration.Find(decls, domainsetting.Key(tc.key))

			assert.Equal(t, tc.found, found)
			assert.Equal(t, tc.want, got)
		})
	}
}
