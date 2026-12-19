package invoke_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/invoke"
)

func TestFinishedToolsAnswerWithPlainTextOnly(t *testing.T) {
	for _, name := range []string{invoke.NameList, invoke.NameScope} {
		t.Run(name, func(t *testing.T) {
			outcome, err := newRig().call(name, `{}`)
			equal(t, nil, err)
			equal(t, "", outcome.WaitID)
			equal(t, false, outcome.Result.IsError)
			equal(t, []answer.Image(nil), outcome.Result.Images)
			equal(t, true, outcome.Result.Text != "")
		})
	}
}
