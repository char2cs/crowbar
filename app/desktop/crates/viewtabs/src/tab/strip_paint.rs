use gpui::Hsla;

use crate::tab::shell_look::ShellLook;

#[derive(Debug, Clone, Copy)]
pub(crate) struct StripPaint {
    pub(crate) look: ShellLook,
    pub(crate) ink: Hsla,
    pub(crate) on_tint: Hsla,
}
