pub(crate) mod layer;
pub(crate) mod list;
pub(crate) mod search;
pub(crate) mod swipe;
pub(crate) mod touch;

use crate::gesture::layer::Layer;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Gesture {
    Back(Layer),
    Deeper(Layer),
    Strip,
    NextSpace,
    Search,
}
