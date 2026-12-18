mod builder;
mod cell_colors;
mod segment;
mod style;

pub(crate) use builder::{Builder, cell_columns};
pub use segment::Segment;
pub use style::background_span::BackgroundSpan;
pub use style::style_flags::StyleFlags;
pub use style::style_span::StyleSpan;
pub use style::underline::Underline;

#[derive(Debug, Clone, Default, PartialEq, Eq, Hash)]
pub struct Row {
    pub backgrounds: Vec<BackgroundSpan>,
    pub segments: Vec<Segment>,
}
