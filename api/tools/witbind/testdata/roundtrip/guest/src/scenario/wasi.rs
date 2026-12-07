use crate::check::{Outcome, check};
use crate::wasi::clocks::wall_clock::{self, Datetime};
use crate::wasi::random::random;

const NOW_SECONDS: u64 = (1 << 40) | 9;

pub fn run() -> Outcome {
    let now = wall_clock::now();
    check(
        "wasi.now",
        (now.seconds, now.nanoseconds),
        (NOW_SECONDS, 999),
    )?;
    let Datetime {
        seconds,
        nanoseconds,
    } = wall_clock::resolution();
    check("wasi.resolution", (seconds, nanoseconds), (0, 1))?;
    check("wasi.bytes", random::get_random_bytes(4), vec![1, 2, 3, 4])?;
    check("wasi.u64", random::get_random_u64(), u64::MAX)
}
