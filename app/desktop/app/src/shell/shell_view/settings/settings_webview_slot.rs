use gpui::{Bounds, Pixels};

pub(super) struct Slot {
    pub(super) extension: String,
    pub(super) entry: String,
    pub(super) bounds: Option<Bounds<Pixels>>,
}
