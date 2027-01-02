use std::sync::atomic::{AtomicU64, Ordering};
use std::sync::{Arc, Mutex, PoisonError};

use daemonapi::Frame;
use tokio::sync::watch;

use crate::model::live::held::EntityError;
use crate::model::live::state::State;
use crate::model::live::state::change_signal::ChangeSignal;

pub(crate) struct Hub {
    state: Mutex<State>,
    signal: ChangeSignal,
    edits: watch::Sender<()>,
    revision: AtomicU64,
}

impl std::fmt::Debug for Hub {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter.debug_struct("Hub").finish_non_exhaustive()
    }
}

impl Hub {
    pub(crate) fn new(
        state: State,
        signal: ChangeSignal,
    ) -> Arc<Self> {
        Arc::new(Self {
            state: Mutex::new(state),
            signal,
            edits: watch::channel(()).0,
            revision: AtomicU64::new(0),
        })
    }

    pub(crate) fn read<R>(
        &self,
        read: impl FnOnce(&State) -> R,
    ) -> R {
        read(&self.state.lock().unwrap_or_else(PoisonError::into_inner))
    }

    pub(crate) fn edit<R>(
        &self,
        change: impl FnOnce(&mut State) -> R,
    ) -> R {
        self.edit_view(|state| {
            let result = change(state);
            self.revision.fetch_add(1, Ordering::SeqCst);
            result
        })
    }

    pub(crate) fn apply(
        &self,
        host: &str,
        frame: Frame,
    ) {
        for error in self.take(host, frame) {
            tracing::warn!(scope = error.scope(), kind = error.kind(), %error, "an entity was not held");
        }
    }

    fn take(
        &self,
        host: &str,
        frame: Frame,
    ) -> Vec<EntityError> {
        let is_awaited = self.read(|state| {
            let mut hosts = state.hosts.iter();
            hosts.any(|slot| slot.spec.id == host && slot.store.awaits(&frame))
        });
        if !is_awaited {
            return self.edit(|state| state.apply(host, frame));
        }
        let errors = self.quietly(|state| state.apply(host, frame));
        self.revision.fetch_add(1, Ordering::SeqCst);
        self.edits.send_replace(());
        errors
    }

    pub(crate) fn edit_view<R>(
        &self,
        change: impl FnOnce(&mut State) -> R,
    ) -> R {
        let result = change(&mut self.state.lock().unwrap_or_else(PoisonError::into_inner));
        self.edits.send_replace(());
        (self.signal)();
        result
    }

    pub(crate) fn revision(&self) -> u64 {
        self.revision.load(Ordering::SeqCst)
    }

    pub(crate) fn quietly<R>(
        &self,
        change: impl FnOnce(&mut State) -> R,
    ) -> R {
        change(&mut self.state.lock().unwrap_or_else(PoisonError::into_inner))
    }

    pub(crate) async fn until<R>(
        &self,
        mut ready: impl FnMut(&State) -> Option<R>,
    ) -> Option<R> {
        let mut found = None;
        let mut edits = self.edits.subscribe();
        let waited = edits
            .wait_for(|()| {
                found = self.read(&mut ready);
                found.is_some()
            })
            .await;
        if let Err(closed) = waited {
            tracing::debug!("the hub stopped before the awaited state arrived: {closed}");
        }
        found
    }
}

#[cfg(test)]
mod tests {
    use std::sync::atomic::AtomicUsize;

    use super::*;

    fn quiet_hub() -> Arc<Hub> {
        Hub::new(State::new(Vec::new()), Arc::new(|| {}))
    }

    async fn selected_after_waiting(hub: Arc<Hub>) -> Option<String> {
        hub.until(|state| state.engine_host.clone()).await
    }

    #[tokio::test]
    async fn until_waits_for_the_edit_that_makes_the_state_ready() {
        let hub = quiet_hub();
        let waiter = tokio::spawn(selected_after_waiting(Arc::clone(&hub)));
        hub.edit(|state| state.adding.insert("p".into()));
        tokio::task::yield_now().await;
        assert!(!waiter.is_finished());
        hub.edit(|state| state.engine_host = Some("h".into()));
        assert_eq!(waiter.await.unwrap().as_deref(), Some("h"));
    }

    #[test]
    fn an_edit_signals_and_a_read_does_not() {
        let signals = Arc::new(AtomicUsize::new(0));
        let counter = Arc::clone(&signals);
        let hub = Hub::new(
            State::new(Vec::new()),
            Arc::new(move || {
                counter.fetch_add(1, Ordering::SeqCst);
            }),
        );
        assert!(hub.read(|state| state.hosts.is_empty()));
        assert_eq!(signals.load(Ordering::SeqCst), 0);
        hub.edit_view(|state| state.visiting = Some("p".into()));
        let counted = (signals.load(Ordering::SeqCst), hub.revision());
        assert_eq!(counted, (1, 0), "a view edit signals and lists nothing new");
        hub.edit(|state| state.engine_host = Some("x".into()));
        let counted = (signals.load(Ordering::SeqCst), hub.revision());
        assert_eq!(counted, (2, 1));
        assert_eq!(
            hub.read(|state| state.engine_host.clone()).as_deref(),
            Some("x")
        );
    }

    const ROW: &str = r#"{"t":"entity","scope":"space:n","kind":"thread","id":"t","v":1,"data":{"thread":"t","spaceId":"n"}}"#;
    const LANDED: &str = r#"{"t":"synced","scope":"space:n"}"#;
    const LISTED: &str =
        r#"{"t":"entity","scope":"spaces","kind":"space","id":"n","v":1,"data":{"id":"n"}}"#;

    #[test]
    fn a_tree_that_arrives_is_told_once_it_is_whole_and_row_by_row_after_that() {
        const CASES: [(&str, &str, usize); 5] = [
            ("a space", LISTED, 1),
            ("a row of a tree that is not whole", ROW, 1),
            ("another", ROW, 1),
            ("the tree is whole", LANDED, 2),
            ("a row that changes later", ROW, 3),
        ];
        let signals = Arc::new(AtomicUsize::new(0));
        let counter = Arc::clone(&signals);
        let signal = move || {
            counter.fetch_add(1, Ordering::SeqCst);
        };
        let (state, _daemon) = crate::test_support::state();
        let hub = Hub::new(state, Arc::new(signal));
        for (name, frame, wanted) in CASES {
            hub.apply("local", Frame::decode(frame).unwrap());
            assert_eq!(signals.load(Ordering::SeqCst), wanted, "{name}");
        }
        assert!(hub.read(|state| state.hosts[0].store.threads.get("t").is_some()));
    }
}
