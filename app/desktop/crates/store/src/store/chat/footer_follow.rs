use crate::Store;
use crate::footer::{Opened, Question};
use crate::model::live::{DraftThread, State};
use crate::model::sidebar::reads::host_of;

fn opened_footer(
    state: &State,
    (pane, draft): (&str, &DraftThread),
) -> Option<Opened> {
    let slot = host_of(state, &draft.space)?;
    Some(Opened {
        pane: pane.to_owned(),
        host: slot.spec.id.clone(),
        client: slot.client.clone(),
        question: Question::new(&draft.space, &draft.folder, draft.mode),
    })
}

fn name_of(
    state: &State,
    (space, extension): (&str, &str),
) -> Option<String> {
    let rows = host_of(state, space)?.extensions.rows();
    rows.into_iter()
        .find(|row| row.id == extension)
        .map(|row| row.name)
}

impl Store {
    pub fn follow_footer(
        &self,
        wanted: Option<(&str, &DraftThread)>,
    ) {
        let opened = wanted.and_then(|wanted| self.hub.read(|state| opened_footer(state, wanted)));
        self.fleet.footers().follow(opened);
    }

    pub fn retry_footer(
        &self,
        pane: &str,
    ) {
        self.fleet.footers().retry(pane);
    }

    pub fn resend_footer(
        &self,
        pane: &str,
    ) {
        self.fleet.footers().resend(pane);
    }

    pub fn extension_name(
        &self,
        space: &str,
        extension: &str,
    ) -> Option<String> {
        self.hub.read(|state| name_of(state, (space, extension)))
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use daemonapi::Frame;
    use tokio::sync::mpsc;

    use super::*;
    use crate::footer::Mode;
    use crate::model::live::{HostSpec, Outcome, OutcomeSink};
    use crate::store::Ports;
    use crate::test_support::{FakeDaemon, desk, quiet};

    const PROJECT: &str = r#"{"t":"entity","scope":"spaces","kind":"space","id":"p","v":1,"data":{"id":"p","name":"P"}}"#;
    const PATH: &str = "/v1/slots/new-thread.footer?space=p&folder=f&mode=import";

    fn draft(space: &str) -> DraftThread {
        DraftThread {
            id: "draft-1".into(),
            space: space.into(),
            folder: "f".into(),
            parent: String::new(),
            mode: Mode::Import,
        }
    }

    fn tell_footers(
        sender: &mpsc::UnboundedSender<Outcome>,
        outcome: Outcome,
    ) {
        if matches!(outcome, Outcome::Footer { .. }) {
            drop(sender.send(outcome));
        }
    }

    fn footers_only(sender: mpsc::UnboundedSender<Outcome>) -> OutcomeSink {
        Arc::new(move |outcome| tell_footers(&sender, outcome))
    }

    async fn next_footer(told: &mut mpsc::UnboundedReceiver<Outcome>) -> (String, String) {
        let Some(Outcome::Footer { pane, space, .. }) = told.recv().await else {
            panic!("no footer outcome");
        };
        (pane, space)
    }

    fn store_telling(sender: mpsc::UnboundedSender<Outcome>) -> Store {
        let daemon = FakeDaemon::shared();
        daemon.ok("GET", PATH, "[]");
        let transport: Arc<dyn protocol::DaemonTransport> = daemon;
        let outcome = footers_only(sender);
        let spec = HostSpec {
            id: "local".into(),
            name: "This computer".into(),
            endpoint: None,
        };
        let wiring = Ports {
            desk: desk(),
            signal: quiet(),
            outcome,
            longest_wait: crate::test_support::LONGEST_WAIT,
        };
        let handle = tokio::runtime::Handle::current();
        Store::start(&handle, &transport, vec![spec], wiring)
    }

    #[tokio::test]
    async fn a_followed_draft_asks_the_footer_of_its_folder_and_mode_and_an_unloaded_space_asks_nothing()
     {
        let (sender, mut told) = mpsc::unbounded_channel();
        let store = store_telling(sender);
        store.follow_footer(Some(("pane", &draft("p"))));
        assert_eq!(store.extension_name("p", "git"), None);
        store
            .hub
            .edit(|state| state.apply("local", Frame::decode(PROJECT).unwrap()));
        store.follow_footer(Some(("pane", &draft("p"))));
        let (pane, space) = next_footer(&mut told).await;
        assert_eq!((pane.as_str(), space.as_str()), ("pane", "p"));
        store.follow_footer(None);
    }
}
