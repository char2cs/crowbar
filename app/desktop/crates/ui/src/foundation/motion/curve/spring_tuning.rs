#[derive(Debug, Clone, Copy, PartialEq)]
pub struct SpringTuning {
    pub stiffness: f32,
    pub damping: f32,
    pub mass: f32,
}
