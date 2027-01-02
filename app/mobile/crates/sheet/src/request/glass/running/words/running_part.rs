use serde::{Deserialize, Serialize};

use crate::request::glass::running::words::running_font::RunningFont;
use crate::request::glass::running::words::running_tone::RunningTone;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct RunningPart {
    pub text: String,
    pub tone: RunningTone,
    pub font: RunningFont,
}
