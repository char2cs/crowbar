package call

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	render "github.com/char2cs/crowbar/extensions/git/internal/review/render"

	"go.bytecodealliance.org/cm"

	witcalls "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/calls"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
)

type importedWaits struct {
	imports Imports
}

func New(imports Imports) Waits {
	return importedWaits{imports: imports}
}

func (c importedWaits) Pending(
	timeoutMS uint64,
	onTimeout answer.ToolResult,
	topic string,
) (
	waitID string,
	err error,
) {
	return handover.Text(c.imports.Release, c.imports.Pending(timeoutMS, encodeResult(onTimeout), topic)), nil
}

func (c importedWaits) List(topic string) []string {
	return handover.Records(c.imports.Release, c.imports.List(topic), handover.Text[string])
}

func (c importedWaits) Complete(
	waitID string,
	value render.ToolResult,
) error {
	result := c.imports.Complete(waitID, encodeResult(answer.ToolResult{Text: value.Text}))
	if problem := result.Err(); problem != nil {
		return fmt.Errorf("call: complete %s: %w", waitID, host.Error(c.imports.Release, *problem))
	}
	return nil
}

func encodeResult(result answer.ToolResult) witcalls.ToolResult {
	images := make([]cm.Tuple[string, cm.List[uint8]], 0, len(result.Images))
	for _, image := range result.Images {
		images = append(images, cm.Tuple[string, cm.List[uint8]]{F0: image.Name, F1: cm.ToList(image.Data)})
	}
	return witcalls.ToolResult{Text: result.Text, Images: cm.ToList(images), IsError: result.IsError}
}
