use std::sync::{Arc, Mutex, PoisonError};

use protocol::HostId;

use crate::extensions::declaration::views::entry_view::EntryView;

pub(in crate::model::extensions) type Listener = Arc<dyn Fn(&HostId, &[EntryView]) + Send + Sync>;
pub(in crate::model::extensions) type Listeners = Arc<Mutex<Vec<Listener>>>;
type Hear = Arc<dyn Fn(&[EntryView]) + Send + Sync>;

#[derive(Clone)]
pub struct Changed(Hear);

impl Changed {
    pub fn new(hear: impl Fn(&[EntryView]) + Send + Sync + 'static) -> Self {
        Self(Arc::new(hear))
    }

    pub(crate) fn toward(
        listeners: Listeners,
        host: HostId,
    ) -> Self {
        Self::new(move |entries| announce(&listeners, &host, entries))
    }

    pub(crate) fn hear(
        &self,
        entries: &[EntryView],
    ) {
        (self.0)(entries);
    }
}

fn announce(
    listeners: &Listeners,
    host: &HostId,
    entries: &[EntryView],
) {
    let heard: Vec<Listener> = listeners
        .lock()
        .unwrap_or_else(PoisonError::into_inner)
        .clone();
    for listener in &heard {
        listener(host, entries);
    }
}

impl std::fmt::Debug for Changed {
    fn fmt(
        &self,
        f: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        f.debug_struct("Changed").finish_non_exhaustive()
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Mutex;

    use super::*;

    #[test]
    fn hearing_passes_the_entries_to_the_listener() {
        let heard = Arc::new(Mutex::new(0));
        let sink = Arc::clone(&heard);
        let changed = Changed::new(move |entries| *sink.lock().unwrap() = entries.len());
        let entry: EntryView = serde_json::from_str(r#"{"id":"git"}"#).unwrap();
        changed.hear(&[entry.clone(), entry]);
        assert_eq!(*heard.lock().unwrap(), 2);
    }
}
