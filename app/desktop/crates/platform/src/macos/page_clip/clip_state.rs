use std::cell::Cell;

use crate::macos::clip_shape::ClipShape;
use crate::macos::page_clip::on_press::OnPress;

#[derive(Debug)]
pub(super) struct ClipState {
    pub(super) shape: Cell<ClipShape>,
    pub(super) on_press: Option<OnPress>,
}
