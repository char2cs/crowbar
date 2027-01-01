use std::time::{Duration, Instant};

const FIRST: Duration = Duration::from_millis(250);
const STOOD: Duration = Duration::from_secs(1);

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) struct Backoff {
    next: Duration,
    longest: Duration,
    ready_since: Option<Instant>,
}

impl Backoff {
    pub(crate) fn up_to(longest: Duration) -> Self {
        Self {
            next: FIRST,
            longest,
            ready_since: None,
        }
    }

    pub(crate) fn ready(
        &mut self,
        now: Instant,
    ) {
        self.ready_since = Some(now);
    }

    pub(crate) fn wait(
        &mut self,
        now: Instant,
    ) -> Duration {
        let ready_since = self.ready_since.take();
        if ready_since.is_some_and(|since| now.duration_since(since) >= STOOD) {
            self.reset();
            return Duration::ZERO;
        }
        let wait = self.next;
        self.next = (self.next * 2).min(self.longest);
        wait
    }

    pub(crate) fn reset(&mut self) {
        *self = Self::up_to(self.longest);
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn waits<const N: usize>(
        backoff: &mut Backoff,
        now: Instant,
    ) -> [u64; N] {
        std::array::from_fn(|_| backoff.wait(now).as_millis().try_into().unwrap())
    }

    const CEILINGS: [(u64, [u64; 8]); 2] = [
        (30, [250, 500, 1000, 2000, 4000, 8000, 16000, 30000]),
        (5, [250, 500, 1000, 2000, 4000, 5000, 5000, 5000]),
    ];

    #[test]
    fn waits_double_up_to_the_given_ceiling_and_reset_starts_over() {
        let now = Instant::now();
        for (longest, expected) in CEILINGS {
            let mut backoff = Backoff::up_to(Duration::from_secs(longest));
            assert_eq!(waits(&mut backoff, now), expected);
            backoff.reset();
            assert_eq!(waits(&mut backoff, now), [250, 500]);
        }
    }

    #[test]
    fn only_a_connection_that_stood_is_followed_by_no_wait() {
        let now = Instant::now();
        for (stood, expected) in [(999, [1000, 2000, 4000]), (1000, [0, 250, 500])] {
            let mut backoff = Backoff::up_to(Duration::from_secs(30));
            assert_eq!(waits(&mut backoff, now), [250, 500]);
            backoff.ready(now);
            let lost = now + Duration::from_millis(stood);
            assert_eq!(waits(&mut backoff, lost), expected, "{stood} ms");
        }
    }
}
