use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct PlacesNote {
    pub text: String,
    #[serde(default)]
    pub busy: bool,
    pub retry: Option<String>,
}
