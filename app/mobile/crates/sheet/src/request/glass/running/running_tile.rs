use serde::{Deserialize, Serialize};

use crate::part::button::symbol::Symbol;
use crate::request::glass::running::words::running_tone::RunningTone;
use crate::shape::color::Color;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(tag = "kind", rename_all = "camelCase")]
pub enum RunningTile {
    Letter { letter: String, color: Color },
    Emoji { text: String },
    Symbol { name: Symbol, tone: RunningTone },
    File { path: String },
}
