use gpui::{Bounds, Pixels, SharedString};

use crate::foundation::interaction::reading::part_role::PartRole;
use crate::foundation::motion::Pose;

#[derive(Debug, Clone, PartialEq)]
pub struct ReadPart {
    pub id: SharedString,
    pub label: SharedString,
    pub role: PartRole,
    pub chosen: Pose,
    pub frame: Bounds<Pixels>,
}
