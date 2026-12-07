package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func TestTerminalThemeViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source workbench.Theme
		want   model.TerminalThemeView
	}{
		{
			"both colours",
			workbench.Theme{Background: "#000000", Foreground: "#ffffff"},
			model.TerminalThemeView{Background: "#000000", Foreground: "#ffffff"},
		},
		{
			"unset colours stay empty",
			workbench.Theme{},
			model.TerminalThemeView{},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.TerminalThemeViewOf(tc.source))
		})
	}
}
