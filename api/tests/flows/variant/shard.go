package variant

import (
	"errors"
	"fmt"
	"hash/crc32"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

var ErrInvalidShard = errors.New("variant: shard must be <index>/<total> with 1 <= index <= total")

type Shard struct {
	Index int
	Total int
}

func WholeSuite() Shard {
	return Shard{Index: 1, Total: 1}
}

func ParseShard(
	text string,
) (
	shard Shard,
	err error,
) {
	if text == "" {
		return WholeSuite(), nil
	}
	left, right, found := strings.Cut(text, "/")
	index, indexErr := strconv.Atoi(left)
	total, totalErr := strconv.Atoi(right)
	inRange := index >= 1 && index <= total
	malformed := !found || indexErr != nil || totalErr != nil
	if malformed || !inRange {
		return Shard{}, fmt.Errorf("parse shard: %q: %w", text, ErrInvalidShard)
	}
	return Shard{Index: index, Total: total}, nil
}

func (s Shard) Owns(
	id scenario.ID,
) bool {
	return int(crc32.ChecksumIEEE([]byte(id)))%s.Total == s.Index-1
}
