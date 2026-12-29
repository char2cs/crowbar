package descriptor

import "context"

type Registry interface {
	Get(
		ctx context.Context,
		id string,
		accept func(raw []byte) bool,
	) (
		*Descriptor,
		error,
	)
	List(
		ctx context.Context,
		accept func(raw []byte) bool,
	) (
		[]*Descriptor,
		error,
	)
	ModelManifest() []byte
	Validate(raw []byte) (
		*Descriptor,
		[]RuleFailure,
	)
	Report(raw []byte) Report
	ValidateAll() (
		[]Report,
		error,
	)
	LogAll(ctx context.Context)
	Conform(
		ctx context.Context,
		factory RuntimeFactory,
		raw []byte,
		opts LiveOptions,
	) LiveReport
	Sources() (
		[]Source,
		error,
	)
	EmbeddedSource(id string) (
		Source,
		bool,
	)
	OverridePath(id string) string
	Custom(id string) bool
}
