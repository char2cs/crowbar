use std::future::Future;
use std::sync::Arc;
use std::time::Duration;

use tokio::sync::watch;
use tokio::time::timeout;

pub(crate) const SILENCE_LIMIT: Duration = Duration::from_secs(5);

#[derive(Clone, Debug, Default)]
pub(crate) struct Heard {
    words: Arc<watch::Sender<()>>,
}

impl Heard {
    pub(crate) fn note(&self) {
        self.words.send_replace(());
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
        let mut words = self.words.subscribe();
        while timeout(SILENCE_LIMIT, words.changed()).await.is_ok() {}
    }
}

#[cfg(test)]
mod tests {
    use std::future::pending;

    use tokio::time::{Instant, sleep};

    use super::*;

    const LONG: Duration = Duration::from_secs(60);
    const OFTEN: Duration = Duration::from_secs(4);

    async fn one_word(heard: &Heard) {
        sleep(OFTEN).await;
        heard.note();
    }

    async fn keep_hearing(heard: &Heard) {
        loop {
            one_word(heard).await;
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
        let work = heard.unless_silent(pending::<()>());
        let (silent, ()) = tokio::join!(work, one_word(&heard));
        assert!(silent.is_none());
        assert_eq!(later.elapsed(), OFTEN + SILENCE_LIMIT);
    }
}
