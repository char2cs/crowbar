package count

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCounts_AddSums(t *testing.T) {
	c := Counts{"moved": 2, "kept": 1}

	c.Add(Counts{"moved": 3, "deleted": 4})

	assert.Equal(t, Counts{"moved": 5, "kept": 1, "deleted": 4}, c)
}

func TestCounts_Text(t *testing.T) {
	assert.Equal(t, "", Counts{}.Text())
	assert.Equal(t, "a=1 b=22", Counts{"b": 22, "a": 1}.Text())
}
