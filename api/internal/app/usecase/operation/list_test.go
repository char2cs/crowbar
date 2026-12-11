package operation_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func TestList(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name    string
		fake    *fake
		want    []string
		wantErr error
	}{
		{
			name: "oldest update first",
			fake: &fake{ops: []domainoperation.Operation{
				{ID: "b", UpdatedAt: base.Add(time.Minute)},
				{ID: "a", UpdatedAt: base},
				{ID: "c", UpdatedAt: base.Add(2 * time.Minute)},
			}},
			want: []string{"a", "b", "c"},
		},
		{name: "empty", fake: &fake{}},
		{name: "repository error", fake: &fake{err: errBoom}, wantErr: errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			reader, _, _ := newUsecase(tc.fake)
			got, err := reader.List(context.Background())
			assertOutcome(t, err, tc.wantErr, "")
			assert.Equal(t, tc.want, idsOf(got))
		})
	}
}

func idsOf(
	ops []domainoperation.Operation,
) (
	ids []string,
) {
	for _, op := range ops {
		ids = append(ids, op.ID)
	}
	return ids
}
