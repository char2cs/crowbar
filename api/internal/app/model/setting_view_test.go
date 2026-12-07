package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
)

func TestSettingViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source setting.Value
		want   model.SettingView
	}{
		{
			"global value",
			setting.Value{Key: "git.mode", Raw: "fast"},
			model.SettingView{Key: "git.mode", Value: "fast"},
		},
		{
			"space value",
			setting.Value{Key: "git.mode", Space: "s1", Raw: "slow"},
			model.SettingView{Key: "git.mode", Space: "s1", Value: "slow"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.SettingViewOf(tc.source))
		})
	}
}

func TestSettingViewsOf(t *testing.T) {
	tests := []struct {
		name    string
		sources []setting.Value
		want    []model.SettingView
	}{
		{"empty", nil, []model.SettingView{}},
		{
			"sorted by key then space",
			[]setting.Value{
				{Key: "b.x", Raw: "1"},
				{Key: "a.x", Space: "s2", Raw: "2"},
				{Key: "a.x", Space: "s1", Raw: "3"},
			},
			[]model.SettingView{
				{Key: "a.x", Space: "s1", Value: "3"},
				{Key: "a.x", Space: "s2", Value: "2"},
				{Key: "b.x", Value: "1"},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.SettingViewsOf(tc.sources))
		})
	}
}
