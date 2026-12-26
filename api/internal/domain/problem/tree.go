package problem

import (
	"context"
	"io/fs"
	"slices"

	asynxmodels "github.com/char2cs/asynx/models"
)

func walk(
	err error,
	found func(Code),
) {
	visit(err, func(node error) bool {
		if coded, ok := asCoded(node); ok {
			found(coded.Code)
		}
		if code, ok := foreignCode(node); ok {
			found(code)
		}
		return false
	})
}

func visit(
	err error,
	stop func(error) bool,
) bool {
	if err == nil {
		return false
	}
	if stop(err) {
		return true
	}
	return slices.ContainsFunc(children(err), func(child error) bool {
		return visit(child, stop)
	})
}

func children(
	err error,
) []error {
	switch parent := any(err).(type) {
	case interface{ Unwrap() []error }:
		return parent.Unwrap()
	case interface{ Unwrap() error }:
		return []error{parent.Unwrap()}
	default:
		return nil
	}
}

func is(
	node error,
	target error,
) bool {
	if sameNode(node, target) {
		return true
	}
	matcher, ok := any(node).(interface{ Is(error) bool })
	return ok && matcher.Is(target)
}

func sameNode(
	a error,
	b error,
) bool {
	return any(a) == any(b)
}

func asCoded(
	node error,
) (
	coded *Error,
	ok bool,
) {
	coded, ok = any(node).(*Error)
	return coded, ok
}

func asDetailer(
	node error,
) (
	tool Detailer,
	ok bool,
) {
	tool, ok = any(node).(Detailer)
	return tool, ok
}

func asJoiner(
	node error,
) (
	joiner interface{ Unwrap() []error },
	ok bool,
) {
	joiner, ok = any(node).(interface{ Unwrap() []error })
	return joiner, ok
}

func isCoded(
	node error,
) bool {
	_, ok := any(node).(*Error)
	return ok
}

func isDetailer(
	node error,
) bool {
	_, ok := asDetailer(node)
	return ok
}

func foreign() []struct {
	err  error
	code Code
} {
	return []struct {
		err  error
		code Code
	}{
		{fs.ErrNotExist, NotFound},
		{fs.ErrExist, Conflict},
		{fs.ErrInvalid, InvalidArgument},
		{fs.ErrPermission, Forbidden},
		{asynxmodels.ErrNotFound, NotFound},
		{asynxmodels.ErrValidation, Unprocessable},
		{asynxmodels.ErrPipelineFailed, Conflict},
		{asynxmodels.ErrQueueFull, Unavailable},
		{asynxmodels.ErrShuttingDown, Unavailable},
		{asynxmodels.ErrDeliveryParked, Unavailable},
		{asynxmodels.ErrForgetInProgress, Conflict},
		{context.DeadlineExceeded, Timeout},
	}
}

func foreignCode(node error) (
	Code,
	bool,
) {
	for _, f := range foreign() {
		if is(node, f.err) {
			return f.code, true
		}
	}
	return "", false
}
