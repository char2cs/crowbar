package permission_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/usecase/permission"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errBoom = errors.New("boom")

func moment() time.Time {
	return time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
}

type fake struct {
	grants      map[domain.ExtensionID][]registry.Grant
	steps       []string
	last        registry.Decision
	fail        error
	failGrants  bool
	failRecords bool
}

func (f *fake) Grants(
	_ context.Context,
	id domain.ExtensionID,
) (
	[]registry.Grant,
	error,
) {
	if f.failGrants {
		return nil, errBoom
	}
	return f.grants[id], nil
}

func (f *fake) Approve(
	_ context.Context,
	grantID string,
	decision registry.Decision,
) error {
	f.steps = append(f.steps, "approve "+grantID)
	f.last = decision
	return f.fail
}

func (f *fake) Revoke(
	_ context.Context,
	grantID string,
	decision registry.Decision,
) error {
	f.steps = append(f.steps, "revoke "+grantID)
	f.last = decision
	return f.fail
}

func (f *fake) List(
	context.Context,
) (
	records []*registry.Record,
	err error,
) {
	if f.failRecords {
		return nil, errBoom
	}
	for id := range f.grants {
		records = append(records, &registry.Record{ID: id})
	}
	return records, nil
}

type fixedClock struct{}

func (fixedClock) Now() time.Time { return moment() }

func newApprovals(
	held *fake,
) permission.Approvals {
	return permission.New(held, held, fixedClock{})
}

func TestListSurfacesFailures(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		held *fake
	}{
		{name: "records", held: &fake{failRecords: true}},
		{name: "grants", held: &fake{failGrants: true, grants: map[domain.ExtensionID][]registry.Grant{"demo": nil}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := newApprovals(tc.held).List(context.Background())

			require.ErrorIs(t, err, errBoom)
		})
	}
}

func TestDecisionsRecordTheClientAndTime(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		run  func(permission.Approvals) error
		want string
	}{
		{name: "approve", run: func(a permission.Approvals) error { return a.Approve(context.Background(), "demo:secret", "app-1") }, want: "approve demo:secret"},
		{name: "revoke", run: func(a permission.Approvals) error { return a.Revoke(context.Background(), "demo:secret", "app-1") }, want: "revoke demo:secret"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			held := &fake{}

			require.NoError(t, tc.run(newApprovals(held)))

			assert.Equal(t, []string{tc.want}, held.steps)
			assert.Equal(t, registry.Decision{Client: "app-1", At: moment()}, held.last)
		})
	}
}

func TestDecisionsSurfaceEngineErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		run  func(permission.Approvals) error
	}{
		{name: "approve", run: func(a permission.Approvals) error { return a.Approve(context.Background(), "demo:secret", "app") }},
		{name: "revoke", run: func(a permission.Approvals) error { return a.Revoke(context.Background(), "demo:secret", "app") }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := tc.run(newApprovals(&fake{fail: errBoom}))

			require.ErrorIs(t, err, errBoom)
		})
	}
}

func TestListMapsEveryGrant(t *testing.T) {
	t.Parallel()
	held := &fake{grants: map[domain.ExtensionID][]registry.Grant{
		"demo": {
			{Extension: "demo", Capability: "process:ls", State: "approved", Basis: "turn-on", Decision: registry.Decision{Client: "app", At: moment()}},
			{Extension: "demo", Capability: "net:example.com", State: "revoked"},
			{Extension: "demo", Capability: "secret", State: "needs-approval"},
		},
	}}

	views, err := newApprovals(held).List(context.Background())

	require.NoError(t, err)
	require.Len(t, views, 3)
	assert.Equal(t, "demo", views[0].Extension)
	assert.Equal(t, "process:ls", views[0].Capability)
	assert.Equal(t, "approved", views[0].State)
	assert.Equal(t, "turn-on", views[0].Basis)
	assert.Equal(t, "app", views[0].Client)
	assert.Equal(t, moment(), views[0].DecidedAt)
	assert.Equal(t, "needs-approval", views[1].State)
	assert.Equal(t, "needs-approval", views[2].State)
}
