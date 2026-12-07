//go:build roundtrip

package roundtrip

import (
	"fmt"
	"reflect"
	"sync"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

type Verifier struct {
	mu       sync.Mutex
	failures []string
}

func (v *Verifier) Failures() []string {
	v.mu.Lock()
	defer v.mu.Unlock()
	return append([]string(nil), v.failures...)
}

func (v *Verifier) matches(
	label string,
	got any,
	want any,
) bool {
	if reflect.DeepEqual(got, want) {
		return true
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.failures = append(v.failures, fmt.Sprintf("%s: got %#v, want %#v", label, got, want))
	return false
}

func ok[O any](
	value O,
) (
	bindings.Result[O, bindings.Error],
	error,
) {
	return bindings.Result[O, bindings.Error]{Ok: value}, nil
}

func unit() (
	bindings.Result[bindings.Unit, bindings.Error],
	error,
) {
	return ok(bindings.Unit{})
}

func refuse[O any](
	label string,
) (
	bindings.Result[O, bindings.Error],
	error,
) {
	return bindings.Result[O, bindings.Error]{
		Err:    bindings.ErrorFailed{Value: "mismatch: " + label},
		Failed: true,
	}, nil
}

func reply[O any](
	v *Verifier,
	label string,
	got any,
	want any,
	value O,
) (
	bindings.Result[O, bindings.Error],
	error,
) {
	if !v.matches(label, got, want) {
		return refuse[O](label)
	}
	return ok(value)
}

func replyUnit(
	v *Verifier,
	label string,
	got any,
	want any,
) (
	bindings.Result[bindings.Unit, bindings.Error],
	error,
) {
	return reply(v, label, got, want, bindings.Unit{})
}

func ptr[T any](value T) *T {
	return &value
}

func pair(
	first string,
	second string,
) bindings.Tuple2[string, string] {
	return bindings.Tuple2[string, string]{F0: first, F1: second}
}
