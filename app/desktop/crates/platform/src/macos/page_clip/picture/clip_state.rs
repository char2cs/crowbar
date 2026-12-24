use std::cell::{Cell, RefCell};

use objc2::rc::Retained;
use objc2_app_kit::NSEvent;

use crate::macos::page_clip::press::on_press::OnPress;
use crate::macos::window::clip_shape::ClipShape;

#[derive(Debug)]
pub(crate) struct ClipState {
    pub(crate) shape: Cell<ClipShape>,
    pub(crate) on_press: Option<OnPress>,
    pub(crate) press: RefCell<Option<Retained<NSEvent>>>,
}
