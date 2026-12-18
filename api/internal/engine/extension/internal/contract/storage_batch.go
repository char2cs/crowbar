package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witstorage "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/storage"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const unknownStorageOp = "storage op has an unknown shape"

func (s *Storage) Batch(
	ctx context.Context,
	ops []witstorage.Op,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return settledUnit(s.batch(ctx, ops)), nil
}

func (s *Storage) batch(
	ctx context.Context,
	ops []witstorage.Op,
) (
	err error,
) {
	converted, err := convertStorageOps(ops)
	if err != nil {
		return err
	}
	growth, err := s.batchGrowth(ctx, converted)
	if err != nil {
		return err
	}
	if err = s.admit(ctx, growth); err != nil {
		return err
	}
	return s.ports.Batches.Batch(ctx, s.owner, converted)
}

func (s *Storage) batchGrowth(
	ctx context.Context,
	ops []model.StorageOp,
) (
	growth int,
	err error,
) {
	sizes := map[string]int{}
	for _, op := range ops {
		delta, deltaErr := s.opGrowth(ctx, sizes, op)
		if deltaErr != nil {
			return 0, deltaErr
		}
		growth += delta
	}
	return growth, nil
}

func (s *Storage) opGrowth(
	ctx context.Context,
	sizes map[string]int,
	op model.StorageOp,
) (
	delta int,
	err error,
) {
	size, known := sizes[op.Key]
	if !known {
		prior, rememberErr := s.remember(ctx, op.Key)
		if rememberErr != nil {
			return 0, rememberErr
		}
		size = len(prior)
	}
	next := 0
	if op.Kind == model.StorageSet {
		next = len(op.Value)
	}
	sizes[op.Key] = next
	return next - size, nil
}

func convertStorageOps(
	ops []witstorage.Op,
) (
	converted []model.StorageOp,
	err error,
) {
	converted = make([]model.StorageOp, 0, len(ops))
	for _, op := range ops {
		next, convertErr := convertStorageOp(op)
		if convertErr != nil {
			return nil, convertErr
		}
		converted = append(converted, next)
	}
	return converted, nil
}

func convertStorageOp(
	op witstorage.Op,
) (
	converted model.StorageOp,
	err error,
) {
	switch value := op.(type) {
	case witstorage.OpSet:
		converted = model.StorageOp{Kind: model.StorageSet, Key: value.Value.F0, Value: value.Value.F1, IfRevision: value.Value.F2}
	case witstorage.OpDelete:
		converted = model.StorageOp{Kind: model.StorageDelete, Key: value.Value.F0, IfRevision: value.Value.F1}
	default:
		return converted, model.Invalid{Reason: unknownStorageOp}
	}
	return converted, checkStorageKey(converted.Key)
}
