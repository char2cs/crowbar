package checkout_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
)

type recording struct {
	asked []cli.Request
}

func (r *recording) Run(req cli.Request) (
	result cli.Result,
	err error,
) {
	r.asked = append(r.asked, req)
	return cli.Result{}, nil
}

type hooklessCase struct {
	name     string
	template string
	want     []string
}

func (tc hooklessCase) run(t *testing.T) {
	inner := &recording{}
	_, err := checkout.Hookless(inner).Run(cli.Request{Template: tc.template, Args: []string{"status"}})
	expect.Equal(t, err, nil)
	expect.Equal(t, inner.asked[0].Args, tc.want)
}

func TestEveryGitCallSwitchesHooksOff(t *testing.T) {
	cases := []hooklessCase{
		{"git", cli.TemplateGit, []string{"-c", "core.hooksPath=/dev/null", "status"}},
		{"another program", cli.TemplateGh, []string{"status"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
