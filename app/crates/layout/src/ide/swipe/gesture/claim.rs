use crate::ide::swipe::facts::guard::Guard;
use crate::ide::swipe::track::finger_trail::FingerTrail;
use crate::tree::axis::Axis;
use crate::tree::edge::Edge;

#[derive(Debug, Clone, PartialEq)]
pub struct Claim {
    pub axis: Axis,
    pub toward: Edge,
    pub guard: Guard,
    pub travel: FingerTrail,
    pub lifted: Option<f64>,
}
