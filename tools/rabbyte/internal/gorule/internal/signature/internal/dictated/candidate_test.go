package dictated_test

import "testing"

func TestParamsDirectCalls(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{name: "exported and never called", files: one(exported), want: []string{"model/control.go:5", "model/model.go:7"}},
		{
			name:  "also called directly",
			files: one(model + "\nfunc (m *vtModel) reset() {\n\tm.observeAltScreen(false)\n}\n"),
			want:  []string{"model/control.go:5", "model/model.go:13", "model/model.go:15"},
		},
		{
			name:  "also called from a test",
			files: map[string]string{"model/model.go": header + screen + "var _ = vt.Callbacks{AltScreen: screen}\n", "model/model_test.go": "package model\n\nimport \"testing\"\n\nfunc TestScreen(t *testing.T) {\n\t(screen)(true)\n}\n"},
		},
		{
			name:  "called by an importer",
			files: map[string]string{"model/model.go": exported, "app/app.go": importer + "func f(m *model.Model) {\n\tm.Screen(true)\n}\n"},
		},
		{
			name: "called by an importer of an importer",
			files: map[string]string{
				"model/model.go": exported,
				"mid/mid.go":     "package mid\n\nimport \"github.com/char2cs/crowbar/api/model\"\n\nfunc New() *model.Model { return nil }\n",
				"app/app.go":     "package app\n\nimport \"github.com/char2cs/crowbar/api/mid\"\n\nfunc f() {\n\tmid.New().Screen(true)\n}\n",
			},
		},
		{
			name:  "importer that does not type-check",
			files: map[string]string{"model/model.go": exported, "app/app.go": importer + "var _ model.Model = 1\n"},
		},
		{name: "never used as a value", files: map[string]string{"model/model.go": header + screen}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertExcused(t, test.files, test.want)
		})
	}
}
