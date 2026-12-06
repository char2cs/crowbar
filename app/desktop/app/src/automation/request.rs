use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Eq, Deserialize)]
#[serde(tag = "op")]
pub(crate) enum Request {
    #[serde(rename = "ready")]
    Ready,
    #[serde(rename = "keys")]
    Keys { chord: String },
    #[serde(rename = "type")]
    Type { text: String },
    #[serde(rename = "clock.advance")]
    ClockAdvance { millis: u64 },
    #[serde(rename = "screenshot")]
    Screenshot,
    #[serde(rename = "quit")]
    Quit,
}
