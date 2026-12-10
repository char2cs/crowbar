package model_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestTerminalSessionViewOf(t *testing.T) {
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	tests := []struct {
		name   string
		source domain.TerminalSession
		want   model.TerminalSessionView
	}{
		{
			"without profile",
			domain.TerminalSession{SessionID: "s1", ChatID: "t1", State: "running", CreatedAt: created},
			model.TerminalSessionView{ID: "s1", Thread: "t1", Status: "running", CreatedAt: created},
		},
		{
			"with profile",
			domain.TerminalSession{SessionID: "s2", ChatID: "t1", ProfileID: "p1", State: "exited", CreatedAt: created},
			model.TerminalSessionView{ID: "s2", Thread: "t1", ProfileID: "p1", Status: "exited", CreatedAt: created},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.TerminalSessionViewOf(tc.source))
		})
	}
}
