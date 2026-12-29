package descriptor

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type descriptorService struct {
	descriptors Descriptor
}

func (s *descriptorService) Descriptors(
	ctx context.Context,
) (
	reports []descriptor.Report,
	err error,
) {
	reports, err = s.descriptors.Descriptors(ctx)
	if err != nil {
		return nil, fmt.Errorf("provider: descriptors: %w", err)
	}
	return reports, nil
}

func (s *descriptorService) UploadDescriptor(
	ctx context.Context,
	raw []byte,
) (
	id string,
	err error,
) {
	if len(raw) == 0 {
		return "", problem.New(problem.InvalidArgument, "descriptor is empty")
	}
	id, err = s.descriptors.UploadDescriptor(ctx, raw)
	if err != nil {
		return "", fmt.Errorf("provider: upload descriptor: %w", err)
	}
	return id, nil
}

func (s *descriptorService) RemoveDescriptor(
	ctx context.Context,
	id string,
) error {
	if err := s.descriptors.RemoveDescriptor(ctx, id); err != nil {
		return fmt.Errorf("provider: remove descriptor: %w", err)
	}
	return nil
}

func New(
	descriptors Descriptor,
) Descriptor {
	return &descriptorService{descriptors: descriptors}
}
