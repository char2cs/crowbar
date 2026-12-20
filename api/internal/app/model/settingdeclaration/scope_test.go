package settingdeclaration_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/settingdeclaration"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

func outcome(
	err error,
) problem.Code {
	if err == nil {
		return ""
	}
	return problem.CodeOf(err)
}

func TestCheckSpace(t *testing.T) {
	t.Parallel()
	global := settingdeclaration.Declaration{Key: "shell.size", Scope: domainsetting.ScopeGlobal}
	perSpace := settingdeclaration.Declaration{Key: "git.tab", Scope: domainsetting.ScopeSpace}
	tests := []struct {
		name  string
		decl  settingdeclaration.Declaration
		space string
		want  problem.Code
	}{
		{name: "global without a Space", decl: global},
		{name: "global given a Space", decl: global, space: "s1", want: problem.InvalidArgument},
		{name: "per Space with a Space", decl: perSpace, space: "s1"},
		{name: "per Space without a Space", decl: perSpace, want: problem.InvalidArgument},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, outcome(settingdeclaration.CheckSpace(tc.decl, tc.space)))
		})
	}
}

func TestScopedSpace(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		scope domainsetting.Scope
		want  string
	}{
		{name: "global drops the Space", scope: domainsetting.ScopeGlobal, want: ""},
		{name: "per Space keeps it", scope: domainsetting.ScopeSpace, want: "s1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, settingdeclaration.ScopedSpace(settingdeclaration.Declaration{Scope: tc.scope}, "s1"))
		})
	}
}
