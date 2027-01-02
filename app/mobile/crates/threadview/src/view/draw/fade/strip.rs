use std::ops::Range;

use gpui::{Bounds, Pixels};

pub(crate) struct Strip {
    pub(crate) frame: Bounds<Pixels>,
    pub(crate) along: Range<f32>,
    pub(crate) share: f32,
}
