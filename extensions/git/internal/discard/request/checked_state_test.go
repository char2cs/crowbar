package request_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/request"
)

func TestCheckedJSONMarksARetryAsChecked(t *testing.T) {
	if !(request.Request{RetryState: request.CheckedJSON}).Unchecked() {
		t.Fatal("CheckedJSON retry is not unchecked")
	}
}
