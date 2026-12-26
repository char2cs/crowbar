package model_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func TestGuestReason(t *testing.T) {
	cases := []struct {
		name string
		said string
		want string
	}{
		{name: "the extension's words are the message", said: "work-at-risk 1 file", want: "work-at-risk 1 file"},
		{name: "an extension that said nothing keeps the failure's text", want: "page: failed: work-at-risk 1 file"},
	}
	cause := fault.Failed{Reason: "work-at-risk 1 file"}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reason := model.GuestReason{Err: cause, Said: tc.said}
			wrapped := fmt.Errorf("page: %w", reason)

			require.ErrorIs(t, wrapped, fault.ErrFailed)
			assert.Equal(t, cause.Error(), reason.Error())
			assert.Equal(t, tc.want, problem.Of(wrapped).Message)
		})
	}
}
