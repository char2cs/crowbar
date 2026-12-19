package space

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/icon"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/read"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func putEmoji(
	reader read.Reader,
	icons icon.Icons,
	pictures Pictures,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		id := c.Param(idParam)
		if _, err := reader.Get(ctx, id); err != nil {
			response.Fail(c, err)
			return
		}
		emoji, err := emojiOf(c, pictures.Emojis)
		if err != nil {
			response.Fail(c, err)
			return
		}
		pictures.Files.Remove(ctx, pictures.pathOf(id))
		if _, err := icons.SetEmoji(ctx, id, emoji); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteNoContent(c)
	}
}

func emojiOf(
	c *gin.Context,
	emojis Emojis,
) (
	emoji string,
	err error,
) {
	var in emojiBody
	if err := c.ShouldBindJSON(&in); err != nil || in.Emoji == "" {
		return "", problem.New(problem.InvalidArgument, "emoji required")
	}
	emoji = strings.TrimSpace(in.Emoji)
	if !emojis.IsSingleEmoji(emoji) {
		return "", problem.New(problem.InvalidArgument, "emoji must be a single character")
	}
	return emoji, nil
}
