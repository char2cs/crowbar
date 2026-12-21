package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/reading"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestExtensionSettingViewsOf(t *testing.T) {
	tests := []struct {
		name    string
		entries []reading.ExtensionEntry
		want    []model.SettingView
	}{
		{"empty", nil, []model.SettingView{}},
		{
			"declaration fields beside the value, in the given order",
			[]reading.ExtensionEntry{
				{
					Extension: "git",
					Setting:   registry.Setting{Key: "git.tab", Section: "View", Title: "Tab", Description: "Width", Type: "number", Default: 4.0, Scope: "space"},
					Value:     setting.Value{Key: "git.tab", Space: "s1", Raw: "8"},
				},
				{
					Extension: "git",
					Setting:   registry.Setting{Key: "git.compact", Type: "boolean", Default: false, Scope: "global"},
					Value:     setting.Value{Key: "git.compact", Raw: "false"},
				},
			},
			[]model.SettingView{
				{Key: "git.tab", Extension: "git", Section: "View", Title: "Tab", Description: "Width", Type: "number", Default: 4.0, Scope: "space", Space: "s1", Value: "8"},
				{Key: "git.compact", Extension: "git", Type: "boolean", Default: false, Scope: "global", Value: "false"},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.ExtensionSettingViewsOf(tc.entries))
		})
	}
}
