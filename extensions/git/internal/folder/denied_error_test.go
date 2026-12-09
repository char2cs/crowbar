package folder_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

func TestDeniedErrorNamesTheOperationAndSurvivesWrapping(t *testing.T) {
	wrapped := fmt.Errorf("outer: %w", folder.DeniedError{Op: "process"})
	var denied folder.DeniedError
	if !errors.As(wrapped, &denied) {
		t.Fatal("not matched through wrapping")
	}
	requireText(t, denied.Error(), "folder: process: denied")
}
