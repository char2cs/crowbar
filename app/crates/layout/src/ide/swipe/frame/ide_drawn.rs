use crate::ide::swipe::frame::ide_frame::IdeFrame;
use crate::ide::swipe::track::trail::drawn_point::DrawnPoint;
use crate::layout::tree::edge::Edge;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct IdeDrawn {
    pub frame: IdeFrame,
    pub point: Option<DrawnPoint>,
    pub leaving: Option<Edge>,
}
