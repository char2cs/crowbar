package response_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

func TestWriteMutationOK(t *testing.T) {
	tests := []struct {
		name   string
		status int
		id     string
		want   string
	}{
		{
			name:   "created",
			status: http.StatusCreated,
			id:     "11111111-2222-3333-4444-555555555555",
			want:   `{"success":true,"data":{"id":"11111111-2222-3333-4444-555555555555"}}`,
		},
		{
			name:   "ok",
			status: http.StatusOK,
			id:     "x",
			want:   `{"success":true,"data":{"id":"x"}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, rec := newContext(t)

			response.WriteMutationOK(ctx, tt.status, tt.id)

			assert.Equal(t, tt.status, rec.Code)
			assert.JSONEq(t, tt.want, rec.Body.String())
		})
	}
}
