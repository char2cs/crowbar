package folder_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

func TestRefusedErrorCarriesTheReason(t *testing.T) {
	requireText(t, folder.RefusedError{Reason: "outside grant"}.Error(), "folder: refused: outside grant")
}
