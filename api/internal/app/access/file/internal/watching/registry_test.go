package watching_test

import (
	"strconv"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/access/file/internal/watching"
)

func churn(
	running *sync.WaitGroup,
	open watching.Watches,
	key string,
) {
	running.Go(func() { open.Add(watching.Watch{Key: key, Space: "s1"}) })
	running.Go(func() { open.Remove(key) })
}

func TestWatches(t *testing.T) {
	open := watching.NewWatches()
	var running sync.WaitGroup

	assert.NotPanics(t, func() {
		for index := range 64 {
			churn(&running, open, strconv.Itoa(index%8))
		}
		running.Wait()
	})
}
