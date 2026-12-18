package discard_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func TestMalformedValuesAreInvalid(t *testing.T) {
	for _, id := range []string{discard.ActionDiscard, discard.ActionWorkAtRisk, discard.ActionFolderLabel} {
		t.Run(id, func(t *testing.T) {
			_, err := invoke(t, newWorld(), id, invocation.Call{FolderKey: aKey}, `{`)
			requireKind(t, err, problem.KindInvalid)
		})
	}
}
