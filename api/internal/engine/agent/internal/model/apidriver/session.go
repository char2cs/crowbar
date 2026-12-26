package apidriver

import "context"

type Session interface {
	EstablishSession(
		ctx context.Context,
		canonical string,
		values map[string]string,
	) (
		map[string]string,
		error,
	)
	Dispatch(
		ctx context.Context,
		canonical string,
		values map[string]string,
	) (
		map[string]string,
		error,
	)
}
