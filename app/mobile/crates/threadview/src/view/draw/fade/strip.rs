use std::ops::Range;

use gpui::{Bounds, Pixels};

pub(super) struct Strip {
    pub(super) frame: Bounds<Pixels>,
    pub(super) along: Range<f32>,
    pub(super) share: f32,
}
