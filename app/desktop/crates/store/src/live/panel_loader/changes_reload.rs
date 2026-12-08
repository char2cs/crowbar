use daemonapi::Frame;
use serde_json::Value;
use std::sync::Arc;

use crate::live::panel_loader::load_changes;
use crate::live::state::{Hub, State};

const OPERATION: &str = "operation";
const WORKSPACE: &str = "workspace";

pub(crate) fn touched(frame: &Frame) -> Option<String> {
    let Frame::Entity {
        kind,
        data: Some(data),
        ..
    } = frame
    else {
        return None;
    };
    let subject = data.get("subject").filter(|_| kind == OPERATION)?;
    let id = subject.get("id").and_then(Value::as_str);
    id.filter(|_| subject.get("kind").and_then(Value::as_str) == Some(WORKSPACE))
        .map(str::to_owned)
}

fn followed_in(
    state: &State,
    (host, workspace): (&str, &str),
) -> Vec<(String, daemonapi::Client)> {
    let Some(slot) = state.hosts.iter().find(|slot| slot.spec.id == host) else {
        return Vec::new();
    };
    let followed = state.panels.followed().into_iter();
    followed
        .filter(|chat| {
            let record = slot.store.chats.get(chat);
            record.is_some_and(|record| record.workspace_id == workspace)
        })
        .map(|chat| (chat.to_owned(), slot.client.clone()))
        .collect()
}

pub(crate) async fn reload(
    hub: &Hub,
    touched: (&str, &str),
) {
    let followed = hub.read(|state| followed_in(state, touched));
    for (chat, client) in followed {
        load_changes(hub, &client, &chat).await;
    }
}

pub(crate) fn follow(
    hub: &Arc<Hub>,
    (host, workspace): (String, String),
) {
    let hub = Arc::clone(hub);
    tokio::spawn(async move { reload(&hub, (&host, &workspace)).await });
}

#[cfg(test)]
mod tests {
    use super::*;

    use crate::test_support::state;

    fn hub_of(state: State) -> Arc<Hub> {
        Hub::new(state, Arc::new(|| {}))
    }

    const STATUS: &str = r#"{"branch":"feature","files":[]}"#;

    #[test]
    fn only_an_operation_on_a_workspace_names_what_to_reload() {
        let entity = |kind: &str, subject: &str| {
            let data = format!(r#"{{"subject":{{"kind":"{subject}","id":"w"}}}}"#);
            let text = format!(
                r#"{{"t":"entity","scope":"projects","kind":"{kind}","id":"o","v":2,"data":{data}}}"#
            );
            touched(&Frame::decode(&text).unwrap())
        };
        let gone =
            r#"{"t":"entity","scope":"projects","kind":"operation","id":"o","v":3,"gone":true}"#;
        assert_eq!(
            [
                entity("operation", "workspace"),
                entity("operation", "repo"),
                entity("chat", "workspace"),
                touched(&Frame::decode(gone).unwrap()),
            ],
            [Some("w".to_owned()), None, None, None]
        );
    }

    fn branch_of(
        hub: &Hub,
        chat: &str,
    ) -> Option<String> {
        hub.read(|state| {
            state
                .panels
                .chat(chat)
                .map(|panel| panel.changes.branch.clone())
        })
    }

    fn on_feature(
        daemon: &crate::test_support::FakeDaemon,
        chats: &[&str],
    ) {
        for chat in chats {
            let base = format!("/v0/chats/{chat}/git");
            daemon.ok("GET", &format!("{base}/status"), STATUS);
            daemon.ok("GET", &format!("{base}/diff?staged=false"), "[]");
            daemon.ok("GET", &format!("{base}/diff?staged=true"), "[]");
        }
    }

    #[tokio::test]
    async fn only_the_followed_chats_of_the_touched_workspace_are_read_again() {
        let (mut state, daemon) = state();
        let (window, other) = (state.panels.add(), state.panels.add());
        state
            .panels
            .follow(crate::live::Follower::MAIN, Some("bo".into()));
        state.panels.follow(window, Some("t".into()));
        state.panels.follow(other, Some("hc".into()));
        let hub = hub_of(state);
        on_feature(&daemon, &["bo", "t", "hc"]);
        reload(&hub, ("local", "b")).await;
        reload(&hub, ("elsewhere", "hw")).await;
        let branches = ["bo", "t", "hc"].map(|chat| branch_of(&hub, chat));
        let feature = || Some("feature".to_owned());
        assert_eq!(branches, [feature(), feature(), Some(String::new())]);
    }
}
