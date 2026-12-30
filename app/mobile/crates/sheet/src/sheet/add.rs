pub(crate) mod file;
pub(crate) mod file_state;
pub(crate) mod opens;
pub(crate) mod source;

use serde::{Deserialize, Serialize};

use crate::part::button::Button;
use crate::sheet::add::file::File;
use crate::sheet::add::source::Source;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Add {
    pub title: String,
    pub note: Option<String>,
    pub sources: Vec<Source>,
    pub files: Vec<File>,
    pub hint: Option<String>,
    pub attach: Button,
}
