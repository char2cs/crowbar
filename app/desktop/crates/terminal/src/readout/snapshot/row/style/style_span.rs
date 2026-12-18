use crate::readout::snapshot::palette::Rgb;
use crate::readout::snapshot::row::style::style_flags::StyleFlags;
use crate::readout::snapshot::row::style::underline::Underline;

#[derive(Debug, Clone, PartialEq, Eq, Hash)]
pub struct StyleSpan {
    pub len: usize,
    pub foreground: Rgb,
    pub flags: StyleFlags,
    pub underline: Underline,
}
