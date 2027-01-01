use gpui::{Bounds, Pixels};

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct WebPlace {
    pub page: Bounds<Pixels>,
    pub seen: Bounds<Pixels>,
    pub covered: Pixels,
}
