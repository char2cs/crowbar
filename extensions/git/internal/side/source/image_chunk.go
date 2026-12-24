package source

type ImageChunk struct {
	Data     *string `json:"data"`
	Next     int     `json:"next"`
	TooLarge bool    `json:"too_large"`
}
