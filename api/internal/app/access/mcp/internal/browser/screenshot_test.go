package browser_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBrowserScreenshot_ReturnsAnImage(t *testing.T) {
	access := &fakeBrowser{
		tabs:  []fakeTab{{id: "t1", thread: "a"}},
		reply: `{"png":"iVBORw0KGgo=","width":800,"height":600}`,
	}

	text, images, err := callBrowserImages(access, "browser_screenshot", `{}`)

	require.NoError(t, err)
	require.Equal(t, "Screenshot 800x600", text)
	require.Len(t, images, 1)
	require.Equal(t, "image/png", images[0].MIMEType)
	require.Equal(t, "iVBORw0KGgo=", images[0].Data)
	require.Equal(t, "screenshot", access.calls[0].op)
}

func TestBrowserScreenshot_NoImageIsAnError(t *testing.T) {
	tests := []struct {
		name  string
		reply string
	}{
		{"no png", `{}`},
		{"not an object", `"nope"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			access := &fakeBrowser{tabs: []fakeTab{{id: "t1", thread: "a"}}, reply: tc.reply}

			_, _, err := callBrowserImages(access, "browser_screenshot", `{}`)

			require.ErrorContains(t, err, "no image")
		})
	}
}
