use gpui::{Bounds, Corners, Pixels};
use webview::Touches;

#[derive(Debug, Clone, PartialEq)]
pub(crate) enum Said {
    Place(Bounds<Pixels>, Bounds<Pixels>),
    Rise(Bounds<Pixels>, Bounds<Pixels>),
    Darken(f32),
    Round(Corners<Pixels>),
    Touches(Touches),
    Hide,
}
