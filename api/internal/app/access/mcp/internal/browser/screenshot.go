package browser

import (
	"encoding/json"
	"errors"
	"fmt"

	enginemcp "github.com/char2cs/crowbar/api/internal/engine/mcp"
)

const (
	browserScreenshotTool = "browser_screenshot"
	browserScreenshotMIME = "image/png"
)

var errBrowserNoImage = errors.New("mcp: browser_screenshot: the desktop app returned no image")

func browserScreenshot(
	raw json.RawMessage,
) (
	text string,
	images []enginemcp.Image,
	err error,
) {
	var shot struct {
		PNG    string `json:"png"`
		Width  int    `json:"width"`
		Height int    `json:"height"`
	}
	if err = json.Unmarshal(raw, &shot); err != nil || shot.PNG == "" {
		return "", nil, errBrowserNoImage
	}
	text = fmt.Sprintf("Screenshot %dx%d", shot.Width, shot.Height)
	return text, []enginemcp.Image{{MIMEType: browserScreenshotMIME, Data: shot.PNG}}, nil
}
