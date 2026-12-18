package progress_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/progress"

	"github.com/stretchr/testify/require"
)

func TestReceiptWords(t *testing.T) {
	tests := []struct {
		name      string
		receipt   progress.Receipt
		wantWords string
		wantSent  bool
	}{
		{name: "the words as typed", wantWords: "rename", wantSent: true},
		{name: "words overtaken by a draft", receipt: progress.Receipt{Prefix: "half"}, wantWords: "halfrename", wantSent: true},
		{name: "no words echoed", receipt: progress.Receipt{Blank: true}, wantSent: true},
		{name: "no receipt at all", receipt: progress.Receipt{None: true}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			words, sent := tc.receipt.Words("rename")
			require.Equal(t, tc.wantWords, words)
			require.Equal(t, tc.wantSent, sent)
		})
	}
}
