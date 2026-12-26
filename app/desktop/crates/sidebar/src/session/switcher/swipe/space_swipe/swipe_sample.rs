#[derive(Debug, Clone, Copy, PartialEq)]
pub enum SwipeSample {
    Began { dx: f32, dy: f32 },
    Moved { dx: f32, dy: f32 },
    Ended,
    Cancelled,
}
