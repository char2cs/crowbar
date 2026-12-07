package shell

import (
	"context"
	"encoding/base64"
	"fmt"
)

const opScreenshot = "screenshot"

type Screenshots struct {
	driver caller
}

func NewScreenshots(
	driver caller,
) Screenshots {
	return Screenshots{driver: driver}
}

func (s Screenshots) Screenshot(
	ctx context.Context,
) (
	png []byte,
	err error,
) {
	reply, err := s.driver.Call(ctx, opScreenshot, nil)
	if err != nil {
		return nil, fmt.Errorf("screenshot: %w", err)
	}
	if png, err = base64.StdEncoding.DecodeString(reply.PNG); err != nil {
		return nil, fmt.Errorf("screenshot: decode: %w", err)
	}
	return png, nil
}
