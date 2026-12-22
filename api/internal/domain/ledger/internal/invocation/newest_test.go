package invocation

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type offering struct {
	seq int64
	id  string
}

func TestNewest_OfferKeepsTheHighestSeq(t *testing.T) {
	cases := map[string]struct {
		offers  []offering
		wantID  string
		wantSeq int64
	}{
		"first offer wins":         {offers: []offering{{seq: 5, id: "a"}}, wantID: "a", wantSeq: 5},
		"a higher seq replaces":    {offers: []offering{{seq: 5, id: "a"}, {seq: 9, id: "b"}}, wantID: "b", wantSeq: 9},
		"a lower seq is ignored":   {offers: []offering{{seq: 5, id: "a"}, {seq: 2, id: "b"}}, wantID: "a", wantSeq: 5},
		"an equal seq is ignored":  {offers: []offering{{seq: 5, id: "a"}, {seq: 5, id: "b"}}, wantID: "a", wantSeq: 5},
		"seq zero still registers": {offers: []offering{{seq: 0, id: "a"}}, wantID: "a", wantSeq: 0},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			n := offered(tc.offers)
			assert.Equal(t, tc.wantID, n.id)
			assert.Equal(t, tc.wantSeq, n.seq)
		})
	}
}

func offered(offers []offering) (n newest) {
	for _, o := range offers {
		n.offer(o.seq, o.id)
	}
	return n
}
