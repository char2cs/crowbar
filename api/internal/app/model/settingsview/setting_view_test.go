package settingsview_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/settingsview"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
)

func TestSettingViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source setting.Value
		want   settingsview.SettingView
	}{
		{
			"global value",
			setting.Value{Key: "git.mode", Raw: "fast"},
			settingsview.SettingView{Key: "git.mode", Value: "fast"},
		},
		{
			"space value",
			setting.Value{Key: "git.mode", Space: "s1", Raw: "slow"},
			settingsview.SettingView{Key: "git.mode", Space: "s1", Value: "slow"},
		},
		{
			"reset value",
			setting.Value{Key: "git.mode", Raw: "fast", Reset: true},
			settingsview.SettingView{Key: "git.mode", Value: "fast", Reset: true},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, settingsview.SettingViewOf(tc.source))
		})
	}
}

func TestSettingViewsOf(t *testing.T) {
	tests := []struct {
		name    string
		sources []setting.Value
		want    []settingsview.SettingView
	}{
		{"empty", nil, []settingsview.SettingView{}},
		{
			"sorted by key then space",
			[]setting.Value{
				{Key: "b.x", Raw: "1"},
				{Key: "a.x", Space: "s2", Raw: "2"},
				{Key: "a.x", Space: "s1", Raw: "3"},
			},
			[]settingsview.SettingView{
				{Key: "a.x", Space: "s1", Value: "3"},
				{Key: "a.x", Space: "s2", Value: "2"},
				{Key: "b.x", Value: "1"},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, settingsview.SettingViewsOf(tc.sources))
		})
	}
}
