package fact_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestSubjectOf(t *testing.T) {
	cases := []struct {
		name string
		op   domainoperation.Operation
		want fact.Subject
	}{
		{
			name: "copies space folder and thread",
			op:   domainoperation.Operation{Space: "s1", Folder: "f1", Thread: thread.ID("t1")},
			want: fact.Subject{Space: "s1", Folder: "f1", Thread: thread.ID("t1")},
		},
		{
			name: "empty operation gives empty subject",
			op:   domainoperation.Operation{},
			want: fact.Subject{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, fact.SubjectOf(tc.op))
		})
	}
}
