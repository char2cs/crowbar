package ignore_test

import (
	"errors"
	"io/fs"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/ignore"
)

func TestFilesReadContentAndEntries(t *testing.T) {
	files := wire.NewFiles(disk{content: []byte("*.log\n")})
	content, err := files.ReadFile("/r/.gitignore")
	if err != nil || string(content) != "*.log\n" {
		t.Fatalf("content = %q err = %v", content, err)
	}
}

type missingCase struct {
	name    string
	failure error
	missing bool
}

func (tc missingCase) run(t *testing.T) {
	files := wire.NewFiles(disk{failure: tc.failure})
	_, err := files.ReadFile("/r/.gitignore")
	if errors.Is(err, fs.ErrNotExist) != tc.missing || !errors.Is(err, tc.failure) {
		t.Fatalf("err = %v, missing want %v", err, tc.missing)
	}
}

func TestFilesReportMissingPathsAsNotExisting(t *testing.T) {
	cases := []missingCase{
		{"not found", problem.Error{Kind: problem.KindNotFound}, true},
		{"denied", problem.Error{Kind: problem.KindNeedsApproval}, false},
		{"other", errors.New("boom"), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
