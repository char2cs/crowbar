package folder_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

func TestNotRepositoryErrorNamesTheDirectory(t *testing.T) {
	requireText(t, folder.NotRepositoryError{Dir: "/x"}.Error(), "folder: /x: not a git repository")
}
