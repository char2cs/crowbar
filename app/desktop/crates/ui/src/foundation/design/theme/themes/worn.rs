use gpui::WindowId;

use crate::foundation::design::theme::themes::space_look::SpaceLook;

#[derive(Debug, Clone, Copy, PartialEq)]
pub(super) enum Worn {
    Space(SpaceLook),
    Follows(WindowId),
}
