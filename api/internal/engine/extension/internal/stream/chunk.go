package stream

type Chunk struct {
	Stream Source
	Data   []byte
}
