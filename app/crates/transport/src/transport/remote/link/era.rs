use std::future::Future;
use std::sync::{Mutex, PoisonError};

use tokio_util::sync::CancellationToken;

const GIVEN_UP: &str = "a connection was given up";

#[derive(Debug, Default)]
pub(crate) struct Era {
    over: Mutex<CancellationToken>,
}

impl Era {
    pub(crate) fn current(&self) -> CancellationToken {
        self.over
            .lock()
            .unwrap_or_else(PoisonError::into_inner)
            .clone()
    }

    pub(crate) fn renew(&self) {
        let mut over = self.over.lock().unwrap_or_else(PoisonError::into_inner);
        std::mem::take(&mut *over).cancel();
    }
}

pub(crate) async fn until_one_era<T, F>(attempt: impl Fn() -> F) -> T
where
    F: Future<Output = Option<T>>,
{
    loop {
        match attempt().await.ok_or(GIVEN_UP) {
            Ok(outcome) => return outcome,
            Err(why) => tracing::debug!("{why}: dialling again"),
        }
    }
}

#[cfg(test)]
mod tests {
    use std::sync::atomic::{AtomicU32, Ordering};

    use super::*;

    #[test]
    fn a_new_era_ends_what_the_old_one_opened_and_nothing_opened_since() {
        let era = Era::default();
        let before = era.current();
        era.renew();
        let since = era.current();
        assert!(before.is_cancelled());
        assert!(!since.is_cancelled());
    }

    #[tokio::test]
    async fn what_an_era_cut_short_is_begun_again() {
        let left = AtomicU32::new(2);
        let attempt =
            || std::future::ready(left.fetch_sub(1, Ordering::SeqCst).eq(&0).then_some(7));
        assert_eq!(until_one_era(attempt).await, 7);
    }
}
