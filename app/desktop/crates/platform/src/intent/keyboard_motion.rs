#[derive(Debug, Clone, Copy, PartialEq)]
pub struct KeyboardMotion {
    pub height: f64,
    pub seconds: f64,
    pub curve: usize,
}
