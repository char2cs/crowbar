package attachment

type Direct interface {
	Upload(
		threadID string,
		uploadID string,
		originalName string,
		data []byte,
	) (
		StoredAttachment,
		error,
	)
	Get(
		threadID string,
		fileName string,
	) (
		data []byte,
		detected string,
		err error,
	)
	Abort(
		threadID string,
		uploadID string,
	) (
		err error,
	)
}
