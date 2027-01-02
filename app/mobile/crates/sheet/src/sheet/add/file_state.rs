use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Serialize, Deserialize)]
#[serde(tag = "kind", rename_all = "camelCase")]
pub enum FileState {
    Uploading { percent: u8 },
    Waiting,
    Done,
    Failed { retry: bool },
}
