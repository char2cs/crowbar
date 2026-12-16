//go:build tinygo

package importset

import (
	"reflect"
	"testing"
)

func assertBound(
	t *testing.T,
	table any,
) {
	t.Helper()
	value := reflect.ValueOf(table)
	for index := range value.NumField() {
		if value.Field(index).IsNil() {
			t.Errorf("%s is not bound", value.Type().Field(index).Name)
		}
	}
}

func TestRealBindsEveryArea(t *testing.T) {
	real := Real()
	value := reflect.ValueOf(real)
	for index := range value.NumField() {
		assertBound(t, value.Field(index).Interface())
	}
}
