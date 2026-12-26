package model_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

func TestUse_LocalName(t *testing.T) {
	tests := []struct {
		name string
		use  model.Use
		want string
	}{
		{name: "an unaliased use keeps its name", use: model.Use{Name: "item"}, want: "item"},
		{name: "an alias replaces the name", use: model.Use{Name: "item", Alias: "thing"}, want: "thing"},
	}
	for _, tt := range tests {
		if got := tt.use.LocalName(); got != tt.want {
			t.Errorf("%s: LocalName() = %q, want %q", tt.name, got, tt.want)
		}
	}
}
