package dropfix_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/dropfix"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

func TestCarriedBy(t *testing.T) {
	tests := map[string]struct {
		label string
		found bool
	}{
		"recorded label": {label: "Push feat", found: true},
		"other label":    {label: "Merge", found: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			written := dropfix.NewRecordedDrop()
			written.Operations["failed-push"] = operation.Operation{ID: "failed-push", Label: "Push feat"}

			op, found := dropfix.CarriedBy(written, tt.label)

			assert.Equal(t, tt.found, found)
			if tt.found {
				assert.Equal(t, "failed-push", string(op.ID))
			}
		})
	}
}

func TestLegacyOperations_AreDatedAtTheDropMoment(t *testing.T) {
	ops := dropfix.LegacyOperations()

	assert.NotEmpty(t, ops)
	assert.True(t, dropfix.DropMoment().Equal(ops[0].CreatedAt))
	assert.Equal(t, "push rejected", dropfix.DropFailure().Message)
}
