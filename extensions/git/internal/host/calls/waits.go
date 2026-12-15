package call

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/export"

	witcalls "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/calls"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"go.bytecodealliance.org/cm"
)

type Waits struct {
	imports Imports
}

func New(imports Imports) Waits {
	return Waits{imports: imports}
}

func (c Waits) Pending(
	timeoutMS uint64,
	onTimeout guest.ToolResult,
	topic string,
) (
	waitID string,
	err error,
) {
	return c.imports.Pending(timeoutMS, encodeResult(onTimeout), topic), nil
}

func (c Waits) List(topic string) []string {
	waits := c.imports.List(topic)
	return waits.Slice()
}

func (c Waits) Complete(
	waitID string,
	value review.ToolResult,
) error {
	result := c.imports.Complete(waitID, encodeResult(guest.ToolResult{Text: value.Text}))
	if failure := result.Err(); failure != nil {
		return fmt.Errorf("calls: complete %s: %w", waitID, export.DecodeError(*failure))
	}
	return nil
}

func encodeResult(result guest.ToolResult) witcalls.ToolResult {
	images := make([]cm.Tuple[string, cm.List[uint8]], 0, len(result.Images))
	for _, image := range result.Images {
		images = append(images, cm.Tuple[string, cm.List[uint8]]{F0: image.Name, F1: cm.ToList(image.Data)})
	}
	return witcalls.ToolResult{Text: result.Text, Images: cm.ToList(images), IsError: result.IsError}
}
