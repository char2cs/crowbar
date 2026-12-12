package registry

import "context"

type RecordValues struct {
	registry *Registry
}

func NewRecordValues(
	registry *Registry,
) *RecordValues {
	return &RecordValues{registry: registry}
}

func (v *RecordValues) List(
	ctx context.Context,
) (
	values []Record,
	err error,
) {
	listed, err := v.registry.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, held := range listed {
		values = append(values, *held)
	}
	return values, nil
}
