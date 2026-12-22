package view_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder/ignore"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/system/catalogue"
	"github.com/char2cs/crowbar/api/internal/app/access/document"
	"github.com/char2cs/crowbar/api/internal/app/access/file"
	"github.com/char2cs/crowbar/api/internal/app/access/search"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/read"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
	"github.com/char2cs/crowbar/api/internal/engine/extension/view"
)

var (
	_                      = func() file.Access { return file.New(nil, view.NewFolderConstraints(nil), nil, nil, nil, nil) }
	_ search.Constraints   = view.NewFolderConstraints(nil)
	_ document.Constraints = view.NewFolderConstraints(nil)
	_ catalogue.Source     = view.NewCatalogueSource(nilCatalogued{})
)

type constraintsCase struct {
	name    string
	held    []shape.ConstraintRule
	failure error
	want    []ignore.Rule
}

func TestFolderConstraintsConstraints(t *testing.T) {
	tests := []constraintsCase{
		{
			name: "a folder with a stored rule",
			held: []shape.ConstraintRule{{On: "file-write", Effect: "deny", Reason: "locked"}},
			want: []ignore.Rule{{On: "file-write", Effect: "deny", Reason: "locked"}},
		},
		{name: "a folder without rules"},
		{name: "a failing store", failure: errors.New("refused")},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c constraintsCase) check(t *testing.T) {
	rules := &askedRules{held: c.held, failure: c.failure}
	constraints := view.NewFolderConstraints(rules)

	got, err := constraints.Constraints(t.Context(), "demo", "folder-1")

	require.ErrorIs(t, err, c.failure)
	assert.Equal(t, c.want, got)
	assert.Equal(t, []string{"demo", "folder-1"}, rules.asked)
}

type askedRules struct {
	read.View
	held    []shape.ConstraintRule
	failure error
	asked   []string
}

func (r *askedRules) Constraints(
	_ context.Context,
	owner extension.ID,
	folder string,
) (
	rules []shape.ConstraintRule,
	err error,
) {
	r.asked = []string{owner.String(), folder}
	return r.held, r.failure
}

type nilCatalogued struct{}

func (nilCatalogued) Catalogue() registry.Catalogue {
	return registry.Catalogue{}
}
