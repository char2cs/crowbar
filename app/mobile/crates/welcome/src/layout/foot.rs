use crate::layout::block::Place;

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) enum Foot {
    FromTop(Place),
    FromBottom(Place, f32),
}
