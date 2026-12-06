package main

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func (t *turn) telemetry(
	ctx context.Context,
	step script.Step,
	_ Scope,
) error {
	frame := Payload{keySessionID: t.wire().SessionID, keyTranscriptPath: t.wire().TranscriptPath, keyCwd: t.wire().Cwd}
	t.emit(ctx, statusLineEvent, "", frame.With(statusFields(actionOf[script.Telemetry](step))))
	return nil
}
