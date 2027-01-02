use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, Default, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct RunningText {
    pub scale: f32,
    pub huge: bool,
    pub name: f32,
    pub mono_name: f32,
    pub name_line: f32,
    pub detail: f32,
    pub mono_detail: f32,
    pub detail_line: f32,
    pub spinner: f32,
    pub gap: f32,
    pub parts_gap: f32,
}
