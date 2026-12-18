use serde::{Deserialize, Serialize};

use crate::extensions::actions::directory_input::DirectoryInput;

#[derive(Debug, Clone, PartialEq, Deserialize, Serialize)]
pub struct ActionInput {
    #[serde(default)]
    pub directory: Option<DirectoryInput>,
}
