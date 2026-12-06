package witbind

import "testing"

type witPackageIDCase struct {
	name      string
	id        WitPackageID
	wantID    string
	wantQuals string
}

func (tc witPackageIDCase) check(t *testing.T) {
	if got := tc.id.String(); got != tc.wantID {
		t.Fatalf("String = %q, want %q", got, tc.wantID)
	}
	if got := tc.id.Qualify("types"); got != tc.wantQuals {
		t.Fatalf("Qualify = %q, want %q", got, tc.wantQuals)
	}
}

func TestWitPackageID(t *testing.T) {
	cases := []witPackageIDCase{
		{
			name:      "versioned",
			id:        WitPackageID{Namespace: "crowbar", Name: "extension", Version: "1.0.0"},
			wantID:    "crowbar:extension@1.0.0",
			wantQuals: "crowbar:extension/types@1.0.0",
		},
		{
			name:      "unversioned",
			id:        WitPackageID{Namespace: "a", Name: "b"},
			wantID:    "a:b",
			wantQuals: "a:b/types",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
