package apidriver

import "context"

type Control interface {
	Send(
		ctx context.Context,
		canonical string,
		values map[string]string,
	) error
	InjectAt(
		ctx context.Context,
		at string,
		values map[string]string,
	) error
	Close() error
}
