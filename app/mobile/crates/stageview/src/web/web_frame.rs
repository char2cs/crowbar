use gpui::{App, Bounds, Corners, Pixels};
use webview::{KeyboardMotion, Touches};

pub trait WebFrame {
    fn place(
        &self,
        place: (Bounds<Pixels>, Bounds<Pixels>),
        cx: &mut App,
    );

    fn place_with_keyboard(
        &self,
        place: (Bounds<Pixels>, Bounds<Pixels>),
        motion: KeyboardMotion,
        cx: &mut App,
    );

    fn darken(
        &self,
        shade: f32,
        cx: &mut App,
    );

    fn round(
        &self,
        corners: Corners<Pixels>,
        cx: &mut App,
    );

    fn set_touches(
        &self,
        touches: Touches,
        cx: &mut App,
    );

    fn hide(
        &self,
        cx: &mut App,
    );
}
