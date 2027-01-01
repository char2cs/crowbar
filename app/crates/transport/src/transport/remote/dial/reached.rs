use http::HeaderValue;
use tokio_util::sync::CancellationToken;

use crate::transport::channel::async_stream::BoxedStream;

pub(crate) struct Reached {
    pub(crate) stream: BoxedStream,
    pub(crate) authorization: HeaderValue,
    pub(crate) era: CancellationToken,
}
