use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "kind", rename_all = "camelCase")]
pub enum StagedFileState {
    Uploading { percent: u8 },
    Waiting,
    Done,
    Failed { retry: bool },
}
