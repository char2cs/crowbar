use std::sync::Arc;

use daemonapi::Frame;
use serde_json::json;
use tokio::sync::mpsc;

use crate::journal_sink::emit;
use crate::live::fleet::host_stream::backoff::Backoff;
use crate::live::fleet::host_stream::host_stream_event::HostStreamEvent;
use crate::live::fleet::host_stream::scope_hold::ScopeHold;
use crate::live::fleet::host_stream::terminal_offer::read_terminal_support;
use crate::live::fleet::host_stream::{HostStream, Wire, icon_fetch};
use crate::live::held::LinkState;
use crate::live::held::PROJECTS_SCOPE;
use crate::live::panel_loader::{changes_reload, followed_ask};

const RESYNC: &str = "resync";

impl HostStream {
    pub(super) fn on_text(
        &self,
        text: &str,
        wire: Wire<'_>,
        backoff: &mut Backoff,
    ) {
        let decoded = Frame::decode(text).inspect_err(|error| {
            tracing::warn!(host = %self.host, %error, "a stream frame was unreadable and skipped");
        });
        let Ok(frame) = decoded else {
            return;
        };
        if matches!(frame, Frame::Ready { .. }) {
            backoff.reset();
        }
        self.react(frame, wire);
    }

    fn react(
        &self,
        frame: Frame,
        (outgoing, files): Wire<'_>,
    ) {
        if files.iter().any(|held| held.hear(&frame, outgoing)) {
            return;
        }
        let host = self.host.as_str();
        match &frame {
            Frame::Ready { .. } => self.on_ready(frame, (outgoing, files)),
            Frame::Closed { scope, reason, .. } if scope == PROJECTS_SCOPE && reason == RESYNC => {
                self.subscribe(outgoing);
            },
            Frame::Closed {
                scope,
                reason,
                problem,
            } => emit(&HostStreamEvent::Closed {
                host,
                scope,
                reason,
                problem: problem.as_ref(),
            }),
            Frame::Error { problem } => emit(&HostStreamEvent::Refused { host, problem }),
            _ => {
                self.apply(frame);
                ScopeHold::sync_held(files, outgoing);
            },
        }
    }

    fn on_ready(
        &self,
        frame: Frame,
        (outgoing, files): Wire<'_>,
    ) {
        self.set_link(LinkState::Live);
        self.apply(frame);
        self.subscribe(outgoing);
        let held = files.insert(ScopeHold::new(
            &self.hub,
            &self.host,
            Arc::clone(&self.outcome),
        ));
        held.sync(outgoing);
        self.learn_providers();
    }

    fn learn_providers(&self) {
        let hub = Arc::clone(&self.hub);
        let host = self.host.clone();
        let client = self.client.clone();
        tokio::spawn(async move {
            read_terminal_support(&hub, &host, &client).await;
        });
    }

    fn apply(
        &self,
        frame: Frame,
    ) {
        let touched = changes_reload::touched(&frame);
        self.hub.edit(|state| state.apply(&self.host, frame));
        if let Some(workspace) = touched {
            changes_reload::follow(&self.hub, (self.host.clone(), workspace));
        }
        let handle = tokio::runtime::Handle::current();
        followed_ask::ask(&self.hub, (&handle, &self.outcome));
        icon_fetch::follow(&self.hub, &self.host, &self.client);
    }

    pub(super) fn subscribe(
        &self,
        outgoing: &mpsc::UnboundedSender<String>,
    ) {
        self.hub.edit(|state| state.begin_snapshot(&self.host));
        let request = json!({"op": "sub", "scope": PROJECTS_SCOPE}).to_string();
        if outgoing.send(request).is_err() {
            tracing::debug!(host = %self.host, "the stream closed before the subscription went out");
        }
    }
}

#[cfg(test)]
mod tests {
    use crate::live::Follower;
    use crate::live::fleet::host_stream::test_support::{
        CHAT, LISTING_DEADLINE, READY, SYNCED, pair, project, start, start_on,
    };
    use crate::live::fleet::stream_control::StreamControl;
    use crate::live::held::LinkState;
    use crate::live::state::State;
    use crate::test_support::FakeDaemon;

    #[tokio::test(start_paused = true)]
    async fn ready_subscribes_and_the_snapshot_syncs_the_host() {
        let (connection, mut peer) = pair();
        let rig = start(vec![connection]);
        peer.frames.send(READY.into()).await.unwrap();
        let request = peer.requests.recv().await.unwrap();
        assert_eq!(request, r#"{"op":"sub","scope":"projects"}"#);
        peer.frames.send(project("p")).await.unwrap();
        peer.frames.send(SYNCED.into()).await.unwrap();
        rig.until(|state| state.hosts[0].store.synced() && state.hosts[0].link == LinkState::Live)
            .await;
        assert!(
            rig.hub
                .read(|state| state.hosts[0].store.projects.get("p").is_some())
        );
        rig.controls.send(StreamControl::Resubscribe).unwrap();
        assert_eq!(
            peer.requests.recv().await.unwrap(),
            r#"{"op":"sub","scope":"projects"}"#,
            "a resubscribe asks again"
        );
    }

    #[tokio::test(start_paused = true)]
    async fn a_chat_followed_before_its_host_knew_it_is_listed_once_it_arrives() {
        let daemon = FakeDaemon::shared();
        daemon.ok("GET", "/v0/chats/c/files/tree?path=.", "[]");
        let (connection, mut peer) = pair();
        let rig = start_on(vec![connection], daemon);
        rig.hub
            .edit(|state| state.panels.follow(Follower::MAIN, Some("c".into())));
        peer.frames.send(READY.into()).await.unwrap();
        peer.requests.recv().await.unwrap();
        peer.frames.send(CHAT.into()).await.unwrap();
        peer.frames.send(SYNCED.into()).await.unwrap();
        let listed = rig.until(root_listed);
        tokio::time::timeout(LISTING_DEADLINE, listed)
            .await
            .expect("the root is listed");
    }

    fn root_listed(state: &State) -> bool {
        let panel = crate::test_support::main_panel(state);
        panel.listings.contains_key("")
    }
}
