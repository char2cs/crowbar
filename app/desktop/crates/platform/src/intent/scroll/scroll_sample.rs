use crate::intent::scroll::ScrollPhase;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct ScrollSample {
    pub window_view: Option<usize>,
    pub position: (f64, f64),
    pub dx: f64,
    pub dy: f64,
    pub phase: ScrollPhase,
    pub inverted: bool,
    pub ctrl: bool,
    pub at: f64,
}
