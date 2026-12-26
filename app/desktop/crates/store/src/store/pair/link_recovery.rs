use std::time::{Duration, Instant};

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct LinkRecovery {
    pub at: Instant,
    pub lasted: Duration,
}
