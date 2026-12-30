use http::HeaderValue;

use crate::transport::channel::async_stream::BoxedStream;
use crate::transport::remote::link::Attempt;

pub(crate) struct Reached {
    pub(crate) stream: BoxedStream,
    pub(crate) authorization: HeaderValue,
    pub(crate) attempt: Attempt,
}
