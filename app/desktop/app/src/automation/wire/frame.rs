use serde::Deserialize;

use crate::automation::wire::request::Request;

#[derive(Debug, Deserialize)]
pub(crate) struct Frame {
    pub(crate) id: u64,
    #[serde(flatten)]
    pub(crate) request: Request,
}
