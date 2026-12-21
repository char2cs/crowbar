package host_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig/host"
)

type recorderCase struct {
	name  string
	warns []string
}

func (tc recorderCase) run(t *testing.T) {
	recorder := &host.Recorder{}
	for _, message := range tc.warns {
		recorder.Warn(message)
	}
	if !reflect.DeepEqual(recorder.Messages, tc.warns) {
		t.Fatalf("messages = %v, want %v", recorder.Messages, tc.warns)
	}
}

func TestRecorderKeepsWarnings(t *testing.T) {
	cases := []recorderCase{
		{name: "none"},
		{name: "two", warns: []string{"a", "b"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
