use gpui::{Bounds, Pixels};

pub(crate) struct Slot {
    pub(crate) extension: String,
    pub(crate) entry: String,
    pub(crate) bounds: Option<Bounds<Pixels>>,
}
