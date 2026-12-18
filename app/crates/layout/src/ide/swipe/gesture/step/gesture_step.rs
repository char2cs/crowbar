use crate::ide::swipe::gesture::gate::claim::Claim;

#[derive(Debug, Clone, PartialEq)]
pub enum GestureStep {
    Idle,
    Probe { serial: u64, point: (f32, f32) },
    Claim(Claim),
    Advance { delta: f32, at: f64 },
    Release { at: f64 },
    Abort,
}
