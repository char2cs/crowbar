use std::collections::BTreeSet;
use std::sync::Arc;

use daemonapi::Frame;
use serde_json::Value;
use tokio::sync::mpsc;

use crate::model::live::fleet::host_stream::scope::decorations;
use crate::model::live::fleet::host_stream::scope::extension_reads;
use crate::model::live::fleet::host_stream::scope::file_change::FileChange;
use crate::model::live::fleet::host_stream::scope::scope_wire::{
    is_files, is_followed, listed_of, resubscribe, send, wanted_scopes,
};
use crate::model::live::fleet::host_stream::scope::shown_first::shown_first;
use crate::model::live::load_all;
use crate::model::live::state::Hub;
use crate::model::live::{Outcome, OutcomeSink};

const FILE_CHANGE: &str = "file_change";
const ROOT: &str = "";
const RESYNC: &str = "resync";

pub(crate) struct ScopeHold {
    hub: Arc<Hub>,
    host: String,
    held: BTreeSet<String>,
    outcome: OutcomeSink,
}

impl ScopeHold {
    pub(crate) fn new(
        hub: &Arc<Hub>,
        host: &str,
        outcome: OutcomeSink,
    ) -> Self {
        Self {
            hub: Arc::clone(hub),
            host: host.to_owned(),
            held: BTreeSet::new(),
            outcome,
        }
    }

    pub(crate) fn sync_held(
        files: &mut Option<Self>,
        outgoing: &mpsc::UnboundedSender<String>,
    ) {
        if let Some(held) = files {
            held.sync(outgoing);
        }
    }

    pub(crate) fn ask_anew(
        (hub, host): (&Hub, &str),
        outgoing: &mpsc::UnboundedSender<String>,
    ) {
        let asked = hub.edit(|state| {
            let wanted = wanted_scopes(state, host);
            let slot = state.host_mut(host);
            slot.map_or_default(|slot| slot.store.relist(&wanted))
        });
        for scope in &asked {
            send(outgoing, ("sub", scope));
        }
    }

    pub(crate) fn hear(
        &self,
        frame: &Frame,
        outgoing: &mpsc::UnboundedSender<String>,
    ) -> bool {
        match frame {
            Frame::Signal {
                scope,
                kind,
                id,
                data,
            } if self.holds(scope) => {
                self.signal((scope, id), (kind, data.clone()));
            },
            Frame::Synced { scope, .. } if self.holds(scope) && is_files(scope) => {
                self.synced(scope);
            },
            Frame::Closed { scope, reason, .. } if self.holds(scope) && reason == RESYNC => {
                let hub = (self.hub.as_ref(), self.host.as_str());
                resubscribe(hub, frame, outgoing);
                decorations::follow(&self.hub, (&self.host, scope));
            },
            _ => return false,
        }
        true
    }

    fn holds(
        &self,
        scope: &str,
    ) -> bool {
        self.held.contains(scope)
    }

    fn followed(
        &self,
        scope: &str,
    ) -> bool {
        self.hub
            .read(|state| is_followed(state, (&self.host, scope)))
    }

    pub(crate) fn sync(
        &mut self,
        outgoing: &mpsc::UnboundedSender<String>,
    ) {
        let wanted = self.hub.read(|state| wanted_scopes(state, &self.host));
        for released in self.held.difference(&wanted) {
            send(outgoing, ("unsub", released));
            decorations::forget(&self.hub, (&self.host, released));
        }
        let fresh = wanted.difference(&self.held);
        for held in self.hub.read(|state| shown_first(state, fresh)) {
            send(outgoing, ("sub", held));
            decorations::follow(&self.hub, (&self.host, held));
        }
        self.held = wanted;
    }

    fn synced(
        &self,
        scope: &str,
    ) {
        if !is_files(scope) {
            return;
        }
        if self.followed(scope) {
            self.relist(scope, &[ROOT.to_owned()]);
        }
        let thread = thread_of(scope);
        (self.outcome)(Outcome::FilesSynced { thread });
    }

    fn tell_changed(
        &self,
        (scope, change): (&str, &FileChange),
    ) {
        if !change.changes_text() {
            return;
        }
        let (thread, path) = (thread_of(scope), change.path.clone());
        (self.outcome)(Outcome::FileChanged { thread, path });
    }

    fn signal(
        &self,
        (scope, id): (&str, &str),
        (kind, data): (&str, Option<Value>),
    ) {
        if kind == extension_reads::EVENT {
            return extension_reads::event((&self.host, scope, id), data)
                .into_iter()
                .for_each(|event| (self.outcome)(event));
        }
        if kind == decorations::CHANGED {
            return decorations::hear(&self.hub, (&self.host, scope), data);
        }
        if kind != FILE_CHANGE {
            return;
        }
        let change = data
            .and_then(|data| serde_json::from_value::<FileChange>(data).ok())
            .unwrap_or_default();
        self.tell_changed((scope, &change));
        if !self.followed(scope) {
            return;
        }
        self.relist(scope, &change.relisted());
    }

    fn relist(
        &self,
        scope: &str,
        folders: &[String],
    ) {
        let targets = self
            .hub
            .read(|state| listed_of(state, (&self.host, scope), folders));
        let hub = Arc::clone(&self.hub);
        tokio::spawn(async move { load_all(&hub, targets).await });
    }
}

fn thread_of(scope: &str) -> String {
    let thread = scope.split_once(':').map(|(_, thread)| thread);
    thread.unwrap_or(scope).to_owned()
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::model::live::Follower;
    use crate::model::live::Outcome;
    use crate::test_support::state;

    const HELD: &str = r#"{"t":"closed","scope":"files:hc","reason":"resync"}"#;
    const OTHER: &str = r#"{"t":"synced","scope":"files:elsewhere"}"#;

    const SENT: [&str; 11] = [
        r#"{"op":"sub","scope":"files:hc"}"#,
        r#"{"op":"sub","scope":"operations"}"#,
        r#"{"op":"sub","scope":"space:p"}"#,
        r#"{"op":"sub","scope":"files:hc"}"#,
        r#"{"op":"unsub","scope":"files:hc"}"#,
        r#"{"op":"sub","scope":"files:bo"}"#,
        r#"{"op":"unsub","scope":"files:bo"}"#,
        r#"{"op":"sub","scope":"files:hc"}"#,
        r#"{"op":"unsub","scope":"files:hc"}"#,
        r#"{"op":"sub","scope":"files:bo"}"#,
        r#"{"op":"unsub","scope":"files:bo"}"#,
    ];

    fn unheard(_: Outcome) {}

    fn quiet_hub() -> Arc<Hub> {
        Hub::new(state().0, Arc::new(|| {}))
    }

    fn heard(
        files: &ScopeHold,
        outgoing: &mpsc::UnboundedSender<String>,
    ) -> (bool, bool) {
        let held = Frame::decode(HELD).unwrap();
        let other = Frame::decode(OTHER).unwrap();
        (files.hear(&held, outgoing), files.hear(&other, outgoing))
    }

    fn drain(mut sent: mpsc::UnboundedReceiver<String>) -> Vec<String> {
        std::iter::from_fn(|| sent.try_recv().ok()).collect()
    }

    fn follow(
        hub: &Hub,
        files: &mut Option<ScopeHold>,
        (chat, outgoing): (Option<&str>, &mpsc::UnboundedSender<String>),
    ) {
        hub.edit(|state| state.panels.follow(Follower::MAIN, chat.map(str::to_owned)));
        ScopeHold::sync_held(files, outgoing);
    }

    fn told(
        files: &ScopeHold,
        frames: &[&str],
        outgoing: &mpsc::UnboundedSender<String>,
    ) {
        for frame in frames {
            files.hear(&Frame::decode(frame).unwrap(), outgoing);
        }
    }

    #[tokio::test]
    async fn an_edit_a_new_or_a_removed_file_and_each_resync_reach_the_shell() {
        let hub = quiet_hub();
        let heard = Arc::new(std::sync::Mutex::new(Vec::new()));
        let log = Arc::clone(&heard);
        let outcome: OutcomeSink = Arc::new(move |outcome| log.lock().unwrap().push(outcome));
        let (outgoing, _sent) = mpsc::unbounded_channel();
        let mut files = Some(ScopeHold::new(&hub, "local", outcome));
        hub.edit(|state| state.panels.follow(Follower::MAIN, Some("hc".into())));
        hub.edit(|state| state.watched_chats = ["bo".to_owned()].into());
        ScopeHold::sync_held(&mut files, &outgoing);
        let frames = [
            r#"{"t":"signal","scope":"files:hc","kind":"file_change","data":{"type":"modified","path":"src/a.ts"}}"#,
            r#"{"t":"signal","scope":"files:hc","kind":"file_change","data":{"type":"created","path":"b.ts"}}"#,
            r#"{"t":"signal","scope":"files:hc","kind":"file_change","data":{"type":"deleted","path":"c.ts"}}"#,
            r#"{"t":"synced","scope":"files:hc"}"#,
            r#"{"t":"signal","scope":"files:bo","kind":"file_change","data":{"type":"modified","path":"src/x.ts"}}"#,
        ];
        told(files.as_ref().unwrap(), &frames, &outgoing);
        let changed = |(thread, path): (&str, &str)| Outcome::FileChanged {
            thread: thread.into(),
            path: path.into(),
        };
        let synced = Outcome::FilesSynced {
            thread: "hc".into(),
        };
        let unfocused = changed(("bo", "src/x.ts"));
        assert_eq!(
            *heard.lock().unwrap(),
            [
                changed(("hc", "src/a.ts")),
                changed(("hc", "b.ts")),
                changed(("hc", "c.ts")),
                synced,
                unfocused
            ],
            "the focused chat's thread and every open chat's"
        );
    }

    #[tokio::test]
    async fn the_hold_follows_the_followed_chat_and_hears_only_its_own_scope() {
        let hub = quiet_hub();
        let (outgoing, sent) = mpsc::unbounded_channel();
        let mut files = Some(ScopeHold::new(&hub, "local", Arc::new(unheard)));
        hub.edit(|state| state.panels.follow(Follower::MAIN, Some("hc".into())));
        ScopeHold::sync_held(&mut files, &outgoing);
        ScopeHold::sync_held(&mut files, &outgoing);
        let held = files.as_ref().map(|files| heard(files, &outgoing));
        hub.edit(|state| state.panels.follow(Follower::MAIN, None));
        hub.edit(|state| state.watched_chats = ["bo".to_owned()].into());
        ScopeHold::sync_held(&mut files, &outgoing);
        hub.edit(|state| state.watched_chats.clear());
        ScopeHold::sync_held(&mut files, &outgoing);
        follow(&hub, &mut files, (Some("hc"), &outgoing));
        follow(&hub, &mut files, (Some("bo"), &outgoing));
        follow(&hub, &mut files, (None, &outgoing));
        assert_eq!(held, Some((true, false)));
        assert_eq!(
            drain(sent),
            SENT,
            "held once, asked again on a resync, moved and released with the followed chat; \
             an open chat holds its files only"
        );
    }
}
