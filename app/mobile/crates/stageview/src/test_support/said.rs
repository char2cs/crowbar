use gpui::{Corners, Pixels};
use webview::{CardSide, Touches};

use crate::web::web_place::WebPlace;

#[derive(Debug, Clone, PartialEq)]
pub(crate) enum Said {
    Place(WebPlace),
    Rise(WebPlace),
    Darken(f32),
    UnderACard(Option<CardSide>),
    Round(Corners<Pixels>),
    Touches(Touches),
    Hide,
}
