package row

import "fmt"

func CheckNamed[B any](
	r Row,
	named func(B) bool,
) error {
	body, err := DecodeBody[B](r)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrMalformed, err)
	}
	if !named(body) {
		return fmt.Errorf("%w: %s body is missing a required field", ErrMalformed, r.Kind)
	}
	return nil
}

func CheckTurnNamed[B any](
	r Row,
	named func(B) bool,
) error {
	if r.TurnID == "" {
		return fmt.Errorf("%w: %s without a turn id", ErrMalformed, r.Kind)
	}
	return CheckNamed(r, named)
}

func CheckBody[B any](r Row) error {
	if _, err := DecodeBody[B](r); err != nil {
		return fmt.Errorf("%w: %w", ErrMalformed, err)
	}
	return nil
}
