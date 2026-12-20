//go:build wasip1

package main

import (
	"reflect"
	"testing"
	"time"
)

func TestRealImportsBindsEveryHostFunction(t *testing.T) {
	groups := reflect.ValueOf(realImports())
	for index := range groups.NumField() {
		group := groups.Field(index)
		for member := range group.NumField() {
			if group.Field(member).IsNil() {
				t.Errorf("%s.%s is not bound", groups.Type().Field(index).Name, group.Type().Field(member).Name)
			}
		}
	}
}

func TestSleepReturnsOnceThePauseElapsed(t *testing.T) {
	started := time.Now()
	sleep(time.Millisecond)
	if time.Since(started) < time.Millisecond {
		t.Fatal("sleep returned before the pause elapsed")
	}
}
