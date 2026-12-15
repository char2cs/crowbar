package discard_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func TestMalformedValuesAreInvalid(t *testing.T) {
	for _, id := range []string{discard.ActionDiscard, discard.ActionWorkAtRisk, discard.ActionFolderLabel} {
		t.Run(id, func(t *testing.T) {
			_, err := invoke(t, newWorld(), id, guest.Call{FolderKey: aKey}, `{`)
			requireKind(t, err, guest.KindInvalid)
		})
	}
}
