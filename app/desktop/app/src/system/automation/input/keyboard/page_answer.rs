use std::sync::mpsc::Sender;
use std::sync::{Mutex, PoisonError};

use crate::system::automation::drive::outcome::Outcome;

pub(crate) struct PageAnswer {
    sink: Mutex<Option<Sender<Outcome>>>,
    unanswered: Outcome,
}

impl PageAnswer {
    pub(crate) fn new(
        sink: Sender<Outcome>,
        unanswered: Outcome,
    ) -> Self {
        Self {
            sink: Mutex::new(Some(sink)),
            unanswered,
        }
    }

    pub(crate) fn give(
        &self,
        outcome: Outcome,
    ) {
        let mut held = self.sink.lock().unwrap_or_else(PoisonError::into_inner);
        let Some(sink) = held.take() else {
            return;
        };
        if sink.send(outcome).is_err() {
            tracing::debug!("a driver client left before its page answered");
        }
    }
}

impl Drop for PageAnswer {
    fn drop(&mut self) {
        self.give(self.unanswered.clone());
    }
}

#[cfg(test)]
mod tests {
    use std::sync::mpsc;

    use super::*;

    #[test]
    fn the_first_answer_wins_and_a_dropped_page_gives_the_fallback() {
        let fallback = Outcome::failed("gone");
        let (sink, heard) = mpsc::channel();
        let answered = PageAnswer::new(sink, fallback.clone());
        answered.give(Outcome::Done);
        answered.give(Outcome::failed("late"));
        drop(answered);
        assert_eq!(heard.try_iter().collect::<Vec<_>>(), [Outcome::Done]);

        let (sink, heard) = mpsc::channel();
        drop(PageAnswer::new(sink, fallback.clone()));
        assert_eq!(heard.try_iter().collect::<Vec<_>>(), [fallback]);
    }
}
