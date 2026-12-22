use std::cell::Cell;

use crate::macos::page_clip::press::on_press::OnPress;
use crate::macos::window::clip_shape::ClipShape;

#[derive(Debug)]
pub(crate) struct ClipState {
    pub(crate) shape: Cell<ClipShape>,
    pub(crate) on_press: Option<OnPress>,
}
