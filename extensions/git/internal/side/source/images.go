package source

type Images struct {
	Old      *string `json:"old_blob_base64"`
	New      *string `json:"new_blob_base64"`
	TooLarge bool    `json:"too_large"`
}
