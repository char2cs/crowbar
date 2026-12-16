//go:build tinygo

package imports

import "testing"

func TestSettingImportsAreBound(t *testing.T) {
	assertBound(t, settingImports())
}
