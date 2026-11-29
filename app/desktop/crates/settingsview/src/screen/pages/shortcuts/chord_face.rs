use gpui::{FocusHandle, SharedString};

use crate::frame::PaneWidth;
use crate::screen::pages::shortcuts::chord_look::ChordLook;

pub(crate) struct ChordFace {
    pub(crate) text: SharedString,
    pub(crate) look: ChordLook,
    pub(crate) focus: FocusHandle,
    pub(crate) width: PaneWidth,
}
