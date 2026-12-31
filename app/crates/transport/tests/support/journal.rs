use std::fmt::Debug;

use tokio::sync::mpsc::{UnboundedReceiver, UnboundedSender, unbounded_channel};
use tracing::field::{Field, Visit};
use tracing::span::{Attributes, Id, Record};
use tracing::subscriber::{DefaultGuard, set_default};
use tracing::{Event, Metadata, Subscriber};

const NAME_FIELD: &str = "event";

struct Listener {
    heard: UnboundedSender<String>,
}

impl Visit for &Listener {
    fn record_str(
        &mut self,
        field: &Field,
        value: &str,
    ) {
        if field.name() == NAME_FIELD {
            self.heard.send(value.to_owned()).ok();
        }
    }

    fn record_debug(
        &mut self,
        _: &Field,
        _: &dyn Debug,
    ) {
    }
}

impl Subscriber for Listener {
    fn enabled(
        &self,
        _: &Metadata<'_>,
    ) -> bool {
        true
    }

    fn new_span(
        &self,
        _: &Attributes<'_>,
    ) -> Id {
        Id::from_u64(1)
    }

    fn record(
        &self,
        _: &Id,
        _: &Record<'_>,
    ) {
    }

    fn record_follows_from(
        &self,
        _: &Id,
        _: &Id,
    ) {
    }

    fn event(
        &self,
        event: &Event<'_>,
    ) {
        event.record(&mut &*self);
    }

    fn enter(
        &self,
        _: &Id,
    ) {
    }

    fn exit(
        &self,
        _: &Id,
    ) {
    }
}

pub(crate) struct Journal {
    names: UnboundedReceiver<String>,
    _listening: DefaultGuard,
}

impl Journal {
    pub(crate) fn listen() -> Self {
        let (heard, names) = unbounded_channel();
        Self {
            names,
            _listening: set_default(Listener { heard }),
        }
    }

    pub(crate) async fn tells(
        &mut self,
        wanted: &str,
    ) {
        while self.names.recv().await.is_some_and(|name| name != wanted) {}
    }
}
