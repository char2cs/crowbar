package pr_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
)

func TestASurveyAnswersOnlyForBranchesWithAnOpenPull(t *testing.T) {
	survey := pr.Survey{
		Protected: []string{"main"},
		Open:      []pr.PullRequest{{Head: "feat", Base: "main", Status: "open"}},
		Answered:  true,
	}
	open := pr.Answer{Answered: true, Pull: &survey.Open[0]}
	if got := survey.Of("feat"); !reflect.DeepEqual(got, open) {
		t.Fatalf("feat = %+v, want %+v", got, open)
	}
	unknown := pr.Answer{Protected: true}
	if got := survey.Of("main"); !reflect.DeepEqual(got, unknown) {
		t.Fatalf("main = %+v, want %+v", got, unknown)
	}
}
