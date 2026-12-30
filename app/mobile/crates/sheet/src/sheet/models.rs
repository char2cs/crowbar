use serde::{Deserialize, Serialize};

use crate::part::choice::Choice;
use crate::sheet::provider::Provider;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Models {
    pub title: String,
    pub providers: Vec<Provider>,
    pub provider: Option<String>,
    pub model: Option<String>,
    pub efforts: Vec<Choice>,
    pub effort: Option<String>,
    pub permissions: Vec<Choice>,
    pub permission: Option<String>,
}
