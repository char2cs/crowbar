package protocol

type apidriverFeed interface {
	Frames() <-chan JSONRPCFrame
	Overflowed() bool
}
