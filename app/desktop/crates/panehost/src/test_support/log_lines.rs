use std::sync::{Arc, Mutex, PoisonError};

use tracing::{Dispatch, Event, Level, Metadata, Subscriber, span};

#[derive(Debug, Clone, Default)]
struct Warnings(Arc<Mutex<Vec<String>>>);

impl Subscriber for Warnings {
    fn enabled(
        &self,
        metadata: &Metadata<'_>,
    ) -> bool {
        *metadata.level() == Level::WARN
    }

    fn new_span(
        &self,
        _: &span::Attributes<'_>,
    ) -> span::Id {
        span::Id::from_u64(1)
    }

    fn record(
        &self,
        _: &span::Id,
        _: &span::Record<'_>,
    ) {
    }

    fn record_follows_from(
        &self,
        _: &span::Id,
        _: &span::Id,
    ) {
    }

    fn event(
        &self,
        event: &Event<'_>,
    ) {
        let mut lines = self.0.lock().unwrap_or_else(PoisonError::into_inner);
        lines.push(format!("{event:?}"));
    }

    fn enter(
        &self,
        _: &span::Id,
    ) {
    }

    fn exit(
        &self,
        _: &span::Id,
    ) {
    }
}

pub(crate) fn warnings_of(run: impl FnOnce()) -> Vec<String> {
    let heard = Warnings::default();
    let watching = Dispatch::new(heard.clone());
    let _so_no_thread_decides_alone = Dispatch::new(heard.clone());
    tracing::dispatcher::with_default(&watching, run);
    let mut lines = heard.0.lock().unwrap_or_else(PoisonError::into_inner);
    std::mem::take(&mut *lines)
}

#[cfg(test)]
mod tests {
    use super::*;

    fn quiet() {
        tracing::info!("quiet");
    }

    fn loud() {
        tracing::warn!(page = "p1", "loud");
    }

    #[test]
    fn only_the_warnings_of_the_run_are_heard_with_their_fields() {
        let lines = warnings_of(|| {
            quiet();
            loud();
        });
        assert_eq!(lines.len(), 1, "{lines:?}");
        assert!(
            lines[0].contains("loud") && lines[0].contains("p1"),
            "{lines:?}"
        );
    }
}
