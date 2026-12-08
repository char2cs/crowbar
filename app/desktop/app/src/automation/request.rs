use serde::Deserialize;

use crate::automation::click::Click;
use crate::automation::clipboard_set::ClipboardSet;
use crate::automation::drag::Drag;

#[derive(Debug, Clone, PartialEq, Eq, Deserialize)]
#[serde(tag = "op")]
pub(crate) enum Request {
    #[serde(rename = "ready")]
    Ready,
    #[serde(rename = "keys")]
    Keys { chord: String },
    #[serde(rename = "type")]
    Type { text: String },
    #[serde(rename = "click")]
    Click(Click),
    #[serde(rename = "drag")]
    Drag(Drag),
    #[serde(rename = "clipboard.set")]
    ClipboardSet(ClipboardSet),
    #[serde(rename = "menu")]
    Menu { path: Vec<String> },
    #[serde(rename = "clock.advance")]
    ClockAdvance { millis: u64 },
    #[serde(rename = "pane.query")]
    PaneQuery { pane: String, label: String },
    #[serde(rename = "pane.eval")]
    PaneEval { pane: String, script: String },
    #[serde(rename = "snapshot")]
    Snapshot,
    #[serde(rename = "screenshot")]
    Screenshot,
    #[serde(rename = "quit")]
    Quit,
}
