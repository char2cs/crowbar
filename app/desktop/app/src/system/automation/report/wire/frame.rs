use serde::Deserialize;

use crate::system::automation::report::wire::request::Request;

#[derive(Debug, Deserialize)]
pub(super) struct Frame {
    pub(super) id: u64,
    #[serde(flatten)]
    pub(super) request: Request,
}
