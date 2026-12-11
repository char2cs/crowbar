package thread

func checkUpload(
	id string,
	uploadID string,
	fileName string,
) error {
	if err := requireThread(id); err != nil {
		return err
	}
	if uploadID == "" || fileName == "" {
		return ErrUploadRequired
	}
	return nil
}
