package retry

func New(
	retrier Retrier,
) Retries {
	return &retryService{retrier: retrier}
}
