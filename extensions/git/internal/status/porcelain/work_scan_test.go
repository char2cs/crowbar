package porcelain_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
)

type workCase struct {
	name    string
	records []string
	want    porcelain.Work
}

func (tc workCase) run(t *testing.T) {
	scan := porcelain.NewWorkScan()
	for _, record := range tc.records {
		if _, err := scan.Write([]byte(record + "\x00")); err != nil {
			t.Fatal(err)
		}
	}
	if got := scan.Work(); got != tc.want {
		t.Fatalf("work = %+v, want %+v", got, tc.want)
	}
}

func TestWorkCountsWhatIsNotCommitted(t *testing.T) {
	cases := []workCase{
		{name: "clean", records: []string{"# branch.oid abc", "# branch.head main"}, want: porcelain.Work{Branch: "main"}},
		{
			name: "every kind of change once",
			records: []string{
				"# branch.head feature",
				"1 .M N... 100644 100644 100644 a b changed.txt",
				"2 R. N... 100644 100644 100644 a b R100 now.txt",
				"? was.txt",
				"? new file.txt",
			},
			want: porcelain.Work{Branch: "feature", Uncommitted: 3},
		},
		{
			name:    "a conflict",
			records: []string{"# branch.head main", "u UU N... 100644 100644 100644 100644 a b c clash.txt"},
			want:    porcelain.Work{Branch: "main", Uncommitted: 1, Conflicted: true},
		},
		{
			name:    "a path longer than any path",
			records: []string{"? " + strings.Repeat("x", 100_000)},
			want:    porcelain.Work{Uncommitted: 1},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
