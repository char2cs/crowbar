use gpui::Pixels;
use sheet::Frame;
use stage::{LevelPlace, Sides};

#[derive(Debug, Clone, PartialEq)]
pub struct Standing {
    pub level: u16,
    pub levels: Vec<LevelPlace>,
    pub x: f32,
    pub share_of_the_thread: f32,
    pub leading: Frame,
    pub words: f32,
    pub top: Pixels,
    pub bottom: Pixels,
    pub sides: Sides,
}
