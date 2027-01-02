use std::future::Future;
use std::sync::{Arc, Mutex, PoisonError};
use std::time::Duration;

use tokio::time::{Instant, sleep_until};

pub(crate) const SILENCE_LIMIT: Duration = Duration::from_secs(5);

#[derive(Clone, Debug, Default)]
pub(crate) struct Heard {
    last: Arc<Mutex<Option<Instant>>>,
}

impl Heard {
    pub(crate) fn note(&self) {
        *self.last.lock().unwrap_or_else(PoisonError::into_inner) = Some(Instant::now());
    }

    pub(crate) async fn unless_silent<T>(
        &self,
        work: impl Future<Output = T>,
    ) -> Option<T> {
        tokio::select! {
            biased;
            done = work => Some(done),
            () = self.fell_silent() => None,
        }
    }

    async fn fell_silent(&self) {
        let mut heard = Instant::now();
        while heard.elapsed() < SILENCE_LIMIT {
            sleep_until(heard + SILENCE_LIMIT).await;
            heard = self.last().map_or(heard, |last| last.max(heard));
        }
    }

    fn last(&self) -> Option<Instant> {
        *self.last.lock().unwrap_or_else(PoisonError::into_inner)
    }
}

#[cfg(test)]
mod tests {
    use std::future::pending;

    use tokio::time::sleep;

    use super::*;

    const LONG: Duration = Duration::from_secs(60);
    const OFTEN: Duration = Duration::from_secs(4);

    async fn keep_hearing(heard: &Heard) {
        loop {
            sleep(OFTEN).await;
            heard.note();
        }
    }

    #[tokio::test(start_paused = true)]
    async fn work_that_takes_long_goes_on_while_something_is_heard() {
        let heard = Heard::default();
        tokio::select! {
            done = heard.unless_silent(sleep(LONG)) => assert!(done.is_some()),
            () = keep_hearing(&heard) => {},
        }
    }

    #[tokio::test(start_paused = true)]
    async fn silence_ends_it_once_the_limit_has_passed_since_the_last_word() {
        let heard = Heard::default();
        let began = Instant::now();
        assert!(heard.unless_silent(pending::<()>()).await.is_none());
        assert_eq!(began.elapsed(), SILENCE_LIMIT);
        let later = Instant::now();
        let one_word = async {
            sleep(OFTEN).await;
            heard.note();
        };
        let (silent, ()) = tokio::join!(heard.unless_silent(pending::<()>()), one_word);
        assert!(silent.is_none());
        assert_eq!(later.elapsed(), OFTEN + SILENCE_LIMIT);
    }
}
