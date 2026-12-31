use crate::layout::span::Span;

pub(crate) type Place = (f32, f32, f32);

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct Block {
    pub(crate) left: Span,
    pub(crate) top: Span,
    pub(crate) width: Span,
}
