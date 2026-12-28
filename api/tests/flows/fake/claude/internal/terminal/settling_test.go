package terminal

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSettlingAnswersEachQuestionInTurn(t *testing.T) {
	var asked settling
	asked.answer()
	first, second := asked.ask(), asked.ask()

	asked.answer()

	<-first
	select {
	case <-second:
		require.Fail(t, "the report of the first question answered the second")
	default:
	}
	asked.answer()
	<-second
}
