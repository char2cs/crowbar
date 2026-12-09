use gpui::{Bounds, Pixels};

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct Measured(pub(crate) Bounds<Pixels>);
