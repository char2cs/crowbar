package fixture_test

import (
	"os"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/fixture"
)

type statCase struct {
	name    string
	path    func(f fixture.Fixture) string
	wantErr bool
}

func (tc statCase) run(t *testing.T) {
	f := fixture.New(t, fake.NewRepo(t))
	_, err := f.Files().Stat(tc.path(f))
	failed := (err != nil) != tc.wantErr || (err != nil && !os.IsNotExist(err))
	if failed {
		t.Fatalf("Stat err = %v", err)
	}
}

func TestFilesStatTheRealDisk(t *testing.T) {
	cases := []statCase{
		{name: "existing directory", path: func(f fixture.Fixture) string { return f.Parent() }},
		{name: "missing path", path: func(f fixture.Fixture) string { return f.Parent() + "/missing" }, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
