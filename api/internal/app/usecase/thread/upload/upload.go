package upload

func New(
	chunker Chunker,
) Uploads {
	return &uploadService{chunker: chunker}
}
