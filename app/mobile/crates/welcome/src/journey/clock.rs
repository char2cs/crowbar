use std::time::Instant;

use stage::Motion;

pub(crate) type Clock = (Instant, Motion);
