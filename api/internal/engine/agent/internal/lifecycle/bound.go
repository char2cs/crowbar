package lifecycle

import (
	"fmt"
	"reflect"
)

func bound(
	deps Deps,
) error {
	fields := reflect.ValueOf(deps)
	for i := range fields.NumField() {
		if fields.Field(i).IsZero() {
			return fmt.Errorf("lifecycle: dependency %s is not bound", fields.Type().Field(i).Name)
		}
	}
	return nil
}
