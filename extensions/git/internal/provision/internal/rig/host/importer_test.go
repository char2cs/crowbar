package host_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/intake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig/host"
)

type importCase struct {
	name    string
	request intake.ImportRequest
}

func (tc importCase) run(t *testing.T) {
	importer := &host.Importer{Key: "imported"}
	key, err := importer.Import(invocation.Call{}, tc.request)
	if err != nil || key != "imported" {
		t.Fatalf("key = %q, err = %v", key, err)
	}
	if len(importer.Requests) != 1 || importer.Requests[0] != tc.request {
		t.Fatalf("requests = %+v", importer.Requests)
	}
}

func TestImporterRecordsTheRequest(t *testing.T) {
	cases := []importCase{
		{name: "plain", request: intake.ImportRequest{Branch: "feat"}},
		{name: "locked", request: intake.ImportRequest{Branch: "main", Lock: true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
