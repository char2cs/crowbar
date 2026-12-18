package randomhost

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

const (
	randomMaxBytes   = 1 << 20
	randomWordBytes  = 8
	randomTooLarge   = "random length exceeds the limit"
	randomReadFailed = "contract: random: read: %w"
)

type Import interface {
	GetRandomBytes(
		_ context.Context,
		length uint64,
	) (
		result []uint8,
		err error,
	)
	GetRandomU64(
		ctx context.Context,
	) (
		result uint64,
		err error,
	)
}
type random struct {
	source io.Reader
}

func New(
	source io.Reader,
) Import {
	return &random{source: source}
}

func (r *random) GetRandomBytes(
	_ context.Context,
	length uint64,
) (
	result []uint8,
	err error,
) {
	if length > randomMaxBytes {
		return nil, fault.Invalid{Reason: randomTooLarge}
	}
	result = make([]uint8, length)
	if _, err = io.ReadFull(r.source, result); err != nil {
		return nil, fmt.Errorf(randomReadFailed, err)
	}
	return result, nil
}

func (r *random) GetRandomU64(
	ctx context.Context,
) (
	result uint64,
	err error,
) {
	word, err := r.GetRandomBytes(ctx, randomWordBytes)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint64(word), nil
}
