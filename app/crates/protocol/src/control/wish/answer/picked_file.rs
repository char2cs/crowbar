use serde::{Deserialize, Serialize};

use crate::control::payload::FsPath;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct PickedFile {
    pub name: String,
    pub path: FsPath,
    pub mime: String,
    pub bytes: u64,
}
