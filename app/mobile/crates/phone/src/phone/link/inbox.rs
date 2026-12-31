use std::sync::Arc;

use async_channel::{Receiver, Sender};
use store::{ChangeSignal, Outcome, OutcomeSink};

#[derive(Debug, Clone)]
pub struct Inbox {
    changes: (Sender<()>, Receiver<()>),
    outcomes: (Sender<Outcome>, Receiver<Outcome>),
    links: (Sender<String>, Receiver<String>),
}

impl Default for Inbox {
    fn default() -> Self {
        Self {
            changes: async_channel::bounded(1),
            outcomes: async_channel::unbounded(),
            links: async_channel::unbounded(),
        }
    }
}

impl Inbox {
    #[must_use]
    pub fn signal(&self) -> ChangeSignal {
        let changes = self.changes.0.clone();
        Arc::new(move || tell(&changes, ()))
    }

    #[must_use]
    pub fn sink(&self) -> OutcomeSink {
        let outcomes = self.outcomes.0.clone();
        Arc::new(move |outcome| tell(&outcomes, outcome))
    }

    pub fn open_links(&self) -> impl Fn(Vec<String>) + 'static {
        let links = self.links.0.clone();
        move |opened| opened.into_iter().for_each(|link| tell(&links, link))
    }

    #[must_use]
    pub fn links(&self) -> Receiver<String> {
        self.links.1.clone()
    }

    #[must_use]
    pub fn changes(&self) -> Receiver<()> {
        self.changes.1.clone()
    }

    #[must_use]
    pub fn outcomes(&self) -> Receiver<Outcome> {
        self.outcomes.1.clone()
    }
}

fn tell<News>(
    listener: &Sender<News>,
    news: News,
) {
    if listener.try_send(news).is_err() {
        tracing::trace!("the news is waiting to be heard already, or the app closes");
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn many_changes_are_one_piece_of_news_and_every_result_is_heard() {
        let inbox = Inbox::default();
        let (signal, sink) = (inbox.signal(), inbox.sink());
        signal();
        signal();
        assert_eq!(inbox.changes().len(), 1);
        let results = ["one", "two"].map(|text| Outcome::Noted(text.into()));
        results.iter().cloned().for_each(|outcome| sink(outcome));
        let heard = [inbox.outcomes().try_recv(), inbox.outcomes().try_recv()];
        assert_eq!(heard, results.map(Ok));
    }
}
