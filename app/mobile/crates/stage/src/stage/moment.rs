use std::time::Instant;

use crate::slide::motion::Motion;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Moment {
    pub now: Instant,
    pub width: f32,
    pub motion: Motion,
}
