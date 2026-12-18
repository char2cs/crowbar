use crate::terminal_view::paint::layout::frame::Frame;
use crate::terminal_view::paint::style::colors::Colors;

#[derive(Clone, Copy)]
pub(crate) struct Layers<'a> {
    pub(crate) frame: &'a Frame,
    pub(crate) colors: &'a Colors,
}
