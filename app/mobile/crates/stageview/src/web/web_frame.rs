use gpui::{App, Corners, Pixels};
use webview::{CardSide, KeyboardMotion, Touches};

use crate::web::web_place::WebPlace;

pub trait WebFrame {
    fn place(
        &self,
        place: WebPlace,
        cx: &mut App,
    );

    fn place_with_keyboard(
        &self,
        place: WebPlace,
        motion: KeyboardMotion,
        cx: &mut App,
    );

    fn darken(
        &self,
        shade: f32,
        cx: &mut App,
    );

    fn lie_under_a_card(
        &self,
        side: Option<CardSide>,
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
