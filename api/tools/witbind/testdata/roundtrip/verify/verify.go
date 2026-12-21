//go:build roundtrip

package verify

import (
	"fmt"
	"reflect"
	"sync"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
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

func (v *Verifier) Matches(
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

func Ok[O any](
	value O,
) (
	rtabi.Result[O, rttypes.Error],
	error,
) {
	return rtabi.Result[O, rttypes.Error]{Ok: value}, nil
}

func Unit() (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return Ok(rtabi.Unit{})
}

func Refuse[O any](
	label string,
) (
	rtabi.Result[O, rttypes.Error],
	error,
) {
	return rtabi.Result[O, rttypes.Error]{
		Err:    rttypes.ErrorFailed{Value: "mismatch: " + label},
		Failed: true,
	}, nil
}

func Reply[O any](
	v *Verifier,
	label string,
	got any,
	want any,
	value O,
) (
	rtabi.Result[O, rttypes.Error],
	error,
) {
	if !v.Matches(label, got, want) {
		return Refuse[O](label)
	}
	return Ok(value)
}

func ReplyUnit(
	v *Verifier,
	label string,
	got any,
	want any,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return Reply(v, label, got, want, rtabi.Unit{})
}

func Ptr[T any](value T) *T {
	return &value
}

func Pair(
	first string,
	second string,
) rtabi.Tuple2[string, string] {
	return rtabi.Tuple2[string, string]{F0: first, F1: second}
}
