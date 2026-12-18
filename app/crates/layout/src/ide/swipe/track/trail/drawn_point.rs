use crate::ide::swipe::track::stop::ide_stop::IdeStop;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct DrawnPoint {
    pub from: IdeStop,
    pub to: IdeStop,
    pub k: f32,
}
