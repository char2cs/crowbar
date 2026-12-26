package jsonrpcconn_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

const jsonrpcQueueCapacity = 8192

func TestJSONRPCMailbox_DeliversFramesInArrivalOrder(t *testing.T) {
	fake := newFakeJSONRPCTransport(t)
	conn := overFakeTransport(t, fake)
	methods := []string{"first", "second", "third"}
	for _, method := range methods {
		fake.in <- []byte(fmt.Sprintf(`{"method":%q}`, method))
	}

	for _, want := range methods {
		require.Equal(t, want, (<-conn.Frames()).Method)
	}
	require.False(t, conn.Overflowed())
}

func TestJSONRPCMailbox_FinishedStreamStillDeliversWhatWasQueued(t *testing.T) {
	fake := newFakeJSONRPCTransport(t)
	conn := overFakeTransport(t, fake)
	fake.in <- []byte(`{"method":"queued"}`)
	close(fake.in)

	require.Equal(t, "queued", (<-conn.Frames()).Method)
	_, open := <-conn.Frames()
	require.False(t, open)
}

func TestJSONRPCMailbox_OverflowClosesTheTransportAndDropsTheQueue(t *testing.T) {
	fake := newFakeJSONRPCTransport(t)
	conn := overFakeTransport(t, fake)
	go feedUntilClosed(fake, jsonrpcQueueCapacity+2)

	<-fake.done

	require.True(t, conn.Overflowed())
	delivered := 0
	for range conn.Frames() {
		delivered++
	}
	require.LessOrEqual(t, delivered, 1, "an overflow drops what was queued and closes the stream")
}

func feedUntilClosed(
	fake *fakeJSONRPCTransport,
	count int,
) {
	for range count {
		select {
		case fake.in <- []byte(`{"method":"n"}`):
		case <-fake.done:
			return
		}
	}
}
