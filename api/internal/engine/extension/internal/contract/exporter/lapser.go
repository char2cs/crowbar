package exporter

import "context"

type lapser interface {
	Lapse(
		ctx context.Context,
		id string,
		reason string,
	) error
}
