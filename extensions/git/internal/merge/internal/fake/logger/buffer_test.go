package logger_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/logger"
)

type warnCase struct {
	name  string
	warns []string
}

func (tc warnCase) run(t *testing.T) {
	recorder := logger.New()
	for _, message := range tc.warns {
		recorder.Warn(message)
	}
	if got := recorder.Messages(); !reflect.DeepEqual(got, tc.warns) {
		t.Fatalf("messages = %v, want %v", got, tc.warns)
	}
}

func TestRecorderKeepsWarningsInOrder(t *testing.T) {
	cases := []warnCase{
		{name: "none"},
		{name: "two", warns: []string{"first", "second"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
