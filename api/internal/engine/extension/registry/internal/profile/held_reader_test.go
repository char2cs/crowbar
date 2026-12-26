package profile_test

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

type fakeRegistrations struct {
	fakeRecords
	fakeGrants
	fakeDeclarations
}

type testReaderOfCase struct {
	name    string
	records fakeRecords
	grants  fakeGrants
	decls   fakeDeclarations
	want    profile.Held
	failure bool
}

func TestReaderOf(t *testing.T) {
	tests := []testReaderOfCase{
		{
			name:    "an enabled and approved extension",
			records: fakeRecords{rows: map[domainextension.ID]record.Entry{"alpha": {ID: "alpha", Desired: record.DesiredEnabled}}},
			grants:  fakeGrants{held: map[domainextension.ID][]grant.Grant{"alpha": approved(grant.Approved)}},
			decls:   fakeDeclarations{"alpha": declared("Alpha", "does things")},
			want:    profile.Held{Name: "Alpha", Description: "does things", On: true, Approved: true, MCP: true},
		},
		{
			name:    "a revoked grant is not approved",
			records: fakeRecords{rows: map[domainextension.ID]record.Entry{"alpha": {ID: "alpha", Desired: record.DesiredEnabled}}},
			grants:  fakeGrants{held: map[domainextension.ID][]grant.Grant{"alpha": approved(grant.Revoked)}},
			decls:   fakeDeclarations{"alpha": declared("Alpha", "")},
			want:    profile.Held{Name: "Alpha", On: true, MCP: true},
		},
		{
			name:    "a revoked mcp grant",
			records: fakeRecords{rows: map[domainextension.ID]record.Entry{"alpha": {ID: "alpha", Desired: record.DesiredEnabled}}},
			grants:  fakeGrants{held: map[domainextension.ID][]grant.Grant{"alpha": {{Capability: grant.MCP, State: grant.Revoked}}}},
			decls:   fakeDeclarations{"alpha": declared("Alpha", "")},
			want:    profile.Held{Name: "Alpha", On: true},
		},
		{
			name:    "a disabled extension",
			records: fakeRecords{rows: map[domainextension.ID]record.Entry{"alpha": {ID: "alpha", Desired: record.DesiredDisabled}}},
			decls:   fakeDeclarations{"alpha": declaredUnavailable("Alpha")},
			want:    profile.Held{Name: "Alpha", Approved: true},
		},
		{
			name:    "an undeclared extension is named by its id",
			records: fakeRecords{rows: map[domainextension.ID]record.Entry{"alpha": {ID: "alpha"}}},
			want:    profile.Held{Name: "alpha", Approved: true},
		},
		{
			name: "no stored record",
			want: profile.Held{Name: "alpha"},
		},
		{
			name:    "a record read failure",
			records: fakeRecords{err: errRead},
			failure: true,
		},
		{
			name:    "a grant read failure",
			records: fakeRecords{rows: map[domainextension.ID]record.Entry{"alpha": {ID: "alpha"}}},
			grants:  fakeGrants{err: errRead},
			failure: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testReaderOfCase) run(
	t *testing.T,
) {
	reader := profile.NewReader(fakeRegistrations{tt.records, tt.grants, tt.decls})

	got, err := reader.Of(context.Background(), "alpha")

	if tt.failure {
		require.ErrorIs(t, err, errRead)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, tt.want, got)
}
