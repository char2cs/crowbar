use std::fmt::{Debug, Formatter, Result};
use std::sync::Arc;
use std::time::Instant;

#[derive(Clone)]
pub(crate) struct Clock(Arc<dyn Fn() -> Instant + Send + Sync>);

impl Clock {
    pub(crate) fn new(read: impl Fn() -> Instant + Send + Sync + 'static) -> Self {
        Self(Arc::new(read))
    }

    pub(crate) fn now(&self) -> Instant {
        (self.0)()
    }
}

impl Debug for Clock {
    fn fmt(
        &self,
        formatter: &mut Formatter<'_>,
    ) -> Result {
        formatter.debug_tuple("Clock").field(&self.now()).finish()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_clock_tells_what_its_source_reads() {
        let held = Instant::now();
        assert_eq!(Clock::new(move || held).now(), held);
    }
}
