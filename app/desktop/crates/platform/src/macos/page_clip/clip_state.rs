use std::cell::{Cell, RefCell};

use objc2::rc::Retained;
use objc2_app_kit::NSEvent;

use crate::macos::clip_shape::ClipShape;
use crate::macos::page_clip::on_press::OnPress;

#[derive(Debug)]
pub(super) struct ClipState {
    pub(super) shape: Cell<ClipShape>,
    pub(super) on_press: Option<OnPress>,
    pub(super) press: RefCell<Option<Retained<NSEvent>>>,
}
