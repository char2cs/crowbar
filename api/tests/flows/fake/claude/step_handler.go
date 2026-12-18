package main

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
)

type stepHandler func(
	ctx context.Context,
	step sequence.Step,
	scope Scope,
) error
