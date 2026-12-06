package main

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

type stepHandler func(
	ctx context.Context,
	step script.Step,
	scope Scope,
) error
