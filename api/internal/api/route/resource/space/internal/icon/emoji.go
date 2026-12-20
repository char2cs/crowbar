package icon

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/space/internal/picture"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	domainicon "github.com/char2cs/crowbar/api/internal/app/usecase/space/icon"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/reading"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func putEmoji(
	reader reading.Reader,
	icons domainicon.Icons,
	pictures picture.Pictures,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		id := c.Param(spaceParam)
		if _, err := reader.Get(ctx, id); err != nil {
			response.Fail(c, err)
			return
		}
		emoji, err := emojiOf(c, pictures.Emojis)
		if err != nil {
			response.Fail(c, err)
			return
		}
		pictures.Files.Remove(ctx, pictures.PathOf(id))
		if _, err := icons.SetEmoji(ctx, id, emoji); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteNoContent(c)
	}
}

func emojiOf(
	c *gin.Context,
	emojis picture.Emojis,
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
