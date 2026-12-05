use std::path::PathBuf;

use serde::Deserialize;

#[derive(Debug, Deserialize)]
pub(crate) struct ReadBody {
    pub(crate) path: PathBuf,
    pub(crate) limit: u64,
}
