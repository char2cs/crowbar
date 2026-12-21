//go:build wasip1 || wasip2

package main

import (
	"reflect"
	"testing"
)

func unbound(group reflect.Value) (missing []string) {
	for member := range group.NumField() {
		if group.Field(member).IsNil() {
			missing = append(missing, group.Type().Field(member).Name)
		}
	}
	return missing
}

func TestRealImportsBindsEveryHostFunction(t *testing.T) {
	groups := reflect.ValueOf(realImports())
	for index := range groups.NumField() {
		if missing := unbound(groups.Field(index)); len(missing) != 0 {
			t.Errorf("%s leaves %v unbound", groups.Type().Field(index).Name, missing)
		}
	}
}
