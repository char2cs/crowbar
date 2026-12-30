use std::time::Instant;

pub trait Clock {
    fn now(&self) -> Instant;
}

impl<F: Fn() -> Instant> Clock for F {
    fn now(&self) -> Instant {
        self()
    }
}

#[cfg(test)]
mod tests {
    use std::time::Instant;

    use super::*;

    #[test]
    fn a_closure_tells_the_time_it_returns() {
        let noon = Instant::now();
        let clock = move || noon;
        assert_eq!(Clock::now(&clock), noon);
    }
}
