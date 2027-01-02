use serde::{Deserialize, Serialize};

use crate::control::wish::answer::picked_file::PickedFile;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(tag = "kind", rename_all = "camelCase")]
pub enum WishAnswer {
    Closed,
    PickModel { provider: String, model: String },
    PickEffort { effort: String },
    PickPermission { permission: String },
    PickPlace { place: String },
    RetryPlaces,
    PickEntry { entry: String },
    AddFrom { source: String },
    AddFiles { files: Vec<PickedFile> },
    RemoveFile { file: String },
    RetryFile { file: String },
    Attach,
    Name { text: String },
    Confirmed,
}
