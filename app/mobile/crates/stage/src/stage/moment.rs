use std::time::Instant;

use crate::page::room::Room;
use crate::slide::motion::Motion;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Moment {
    pub now: Instant,
    pub room: Room,
    pub motion: Motion,
}
