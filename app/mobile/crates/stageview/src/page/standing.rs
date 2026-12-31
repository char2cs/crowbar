use gpui::Pixels;
use stage::LevelPlace;

#[derive(Debug, Clone, PartialEq)]
pub struct Standing {
    pub level: u16,
    pub levels: Vec<LevelPlace>,
    pub x: f32,
    pub share_of_the_thread: f32,
    pub top: Pixels,
    pub bottom: Pixels,
}
