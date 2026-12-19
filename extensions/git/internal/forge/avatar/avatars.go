package avatar

import (
	"encoding/base64"
	"net/http"
	"net/url"
	"time"
)

const (
	avatarTimeout     = 10 * time.Second
	maxAvatarBytes    = 2 << 20
	defaultAvatarType = "image/png"
	avatarSize        = "48"
	loginAvatarBase   = "https://avatars.githubusercontent.com/"
	reasonNoSource    = "no avatar source"
	reasonFetch       = "fetch failed"
	reasonStatus      = "unexpected status"
	reasonTooLarge    = "image too large"
)

type Avatars struct {
	fetcher Fetcher
}

func NewAvatars(fetcher Fetcher) *Avatars {
	return &Avatars{fetcher: fetcher}
}

func (a *Avatars) DataURL(login string) (
	dataURL string,
	err error,
) {
	if login == "" {
		return "", &AvatarError{Reason: reasonNoSource}
	}
	return a.DataURLFrom(LoginAvatarURL(login))
}

func (a *Avatars) DataURLFrom(source string) (
	dataURL string,
	err error,
) {
	if source == "" {
		return "", &AvatarError{Reason: reasonNoSource}
	}
	resp, err := a.fetcher.Fetch(FetchRequest{URL: source, Timeout: avatarTimeout})
	if err != nil {
		return "", &AvatarError{URL: source, Reason: reasonFetch, Err: err}
	}
	if resp.Status != http.StatusOK {
		return "", &AvatarError{URL: source, Reason: reasonStatus}
	}
	if len(resp.Body) > maxAvatarBytes {
		return "", &AvatarError{URL: source, Reason: reasonTooLarge}
	}
	contentType := resp.ContentType
	if contentType == "" {
		contentType = defaultAvatarType
	}
	return "data:" + contentType + ";base64," + base64.StdEncoding.EncodeToString(resp.Body), nil
}

func LoginAvatarURL(login string) string {
	if login == "" {
		return ""
	}
	return loginAvatarBase + url.PathEscape(login) + "?size=" + avatarSize
}
