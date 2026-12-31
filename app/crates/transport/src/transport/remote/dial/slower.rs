use std::future::ready;

use futures_util::{StreamExt, stream};
use tokio::task::JoinSet;

use crate::error::Error;

pub(crate) struct Slower<T> {
    running: JoinSet<Result<T, Error>>,
}

impl<T: 'static> Slower<T> {
    pub(crate) fn new(running: JoinSet<Result<T, Error>>) -> Self {
        Self { running }
    }

    pub(crate) async fn find(
        mut self,
        is_wanted: impl Fn(&T) -> bool,
    ) -> Option<T> {
        let answers = stream::poll_fn(|context| self.running.poll_join_next(context));
        let wanted = answers.filter_map(|joined| {
            let answered = joined.map_or(None, Result::ok);
            ready(answered.filter(&is_wanted))
        });
        std::pin::pin!(wanted).next().await
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Call = Option<u8>;

    type Case = (&'static str, &'static [Call], Option<u8>);

    const CASES: [Case; 4] = [
        ("nobody is left", &[], None),
        ("the wanted one is dead", &[None, Some(2)], None),
        ("the wanted one answers", &[Some(1)], Some(1)),
        (
            "it answers among others",
            &[Some(2), None, Some(1)],
            Some(1),
        ),
    ];

    async fn found(calls: &[Call]) -> Option<u8> {
        let dead = || Error::HostUnreachable("dead".into());
        let running = calls
            .iter()
            .map(|call| ready(call.ok_or_else(dead)))
            .collect();
        Slower::new(running).find(|which| *which == 1).await
    }

    async fn every_case() {
        for (what, calls, wanted) in CASES {
            assert_eq!(found(calls).await, wanted, "{what}");
        }
    }

    #[tokio::test]
    async fn the_calls_that_were_overtaken_still_tell_who_answers() {
        every_case().await;
    }
}
