package wasihost

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"

	witrandom "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/random"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

const (
	randomMaxBytes   = 1 << 20
	randomWordBytes  = 8
	randomTooLarge   = "random length exceeds the limit"
	randomReadFailed = "contract: random: read: %w"
)

type randomImport struct {
	source io.Reader
}

func NewRandom(
	source io.Reader,
) witrandom.Host {
	return &randomImport{source: source}
}

func (r *randomImport) GetRandomBytes(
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

func (r *randomImport) GetRandomU64(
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
