//go:build tinygo

package importset

import "testing"

func TestSettingImportsAreBound(t *testing.T) {
	assertBound(t, settingImports())
}
