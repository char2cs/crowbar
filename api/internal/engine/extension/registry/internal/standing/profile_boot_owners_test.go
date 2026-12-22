package standing_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/directory"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/profile"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/standing"
)

var errRead = errors.New("read failed")

type fakeRecords struct {
	rows map[domainextension.ID]record.Entry
	err  error
}

func (f fakeRecords) Find(
	_ context.Context,
	id domainextension.ID,
) (
	*record.Entry,
	error,
) {
	if f.err != nil {
		return nil, f.err
	}
	row, ok := f.rows[id]
	if !ok {
		return nil, nil
	}
	return &row, nil
}

type fakeGrants struct {
	held map[domainextension.ID][]grant.Grant
	err  error
}

func (f fakeGrants) ListGrants(
	_ context.Context,
	id domainextension.ID,
) (
	[]grant.Grant,
	error,
) {
	return f.held[id], f.err
}

type fakeDeclarations map[domainextension.ID]directory.Declaration

func (f fakeDeclarations) Lookup(
	id domainextension.ID,
) (
	directory.Declaration,
	bool,
) {
	held, ok := f[id]
	return held, ok
}

type fakeRegistrations struct {
	fakeRecords
	fakeGrants
	fakeDeclarations
}

func declared(
	name string,
	description string,
) directory.Declaration {
	return directory.Declaration{
		Offer:     contribution.Offer{Entry: contribution.Entry{Name: name, Description: description}},
		Available: true,
	}
}

func declaredUnavailable(
	name string,
) directory.Declaration {
	held := declared(name, "")
	held.Available = false
	return held
}

func approved(state grant.State) []grant.Grant {
	return []grant.Grant{{Capability: grant.MCP, State: grant.Approved}, {Capability: grant.Secret, State: state}}
}

func TestBootOwnersStanding(t *testing.T) {
	records := fakeRecords{rows: map[domainextension.ID]record.Entry{"alpha": {ID: "alpha", Desired: record.DesiredEnabled}}}
	tests := []struct {
		name    string
		records fakeRecords
		want    domainextension.BootOpStanding
		failure error
	}{
		{"an enabled extension", records, domainextension.BootOpStanding{Name: "Alpha", On: true, Approved: true}, nil},
		{"a read failure", fakeRecords{err: errRead}, domainextension.BootOpStanding{}, errRead},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := profile.NewReader(fakeRegistrations{tt.records, fakeGrants{}, fakeDeclarations{"alpha": declared("Alpha", "")}})

			got, err := standing.NewBootOwners(reader).Standing(context.Background(), "alpha")

			require.ErrorIs(t, err, tt.failure)
			assert.Equal(t, tt.want, got)
		})
	}
}
