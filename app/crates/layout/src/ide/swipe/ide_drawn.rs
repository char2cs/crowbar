use crate::ide::swipe::ide_frame::IdeFrame;
use crate::ide::swipe::track::drawn_point::DrawnPoint;
use crate::tree::edge::Edge;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct IdeDrawn {
    pub frame: IdeFrame,
    pub point: Option<DrawnPoint>,
    pub leaving: Option<Edge>,
}
