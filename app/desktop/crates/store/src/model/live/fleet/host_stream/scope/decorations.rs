use std::sync::Arc;

use daemonapi::{Call, Route};
use serde_json::Value;

use crate::model::live::fleet::host_stream::scope::scope_wire::space_of;
use crate::model::live::state::{Hub, State};
use crate::slots::{Change, Reception, SnapshotView};

pub(crate) const CHANGED: &str = "decorations.changed";

pub(crate) fn follow(
    hub: &Arc<Hub>,
    (host, scope): (&str, &str),
) {
    let Some(space) = space_of(scope) else {
        return;
    };
    let Some(client) = hub.read(|state| open(state, (host, space))) else {
        return;
    };
    let hub = Arc::clone(hub);
    let (host, space) = (host.to_owned(), space.to_owned());
    tokio::spawn(async move { read(&hub, &client, (&host, &space)).await });
}

pub(crate) fn hear(
    hub: &Arc<Hub>,
    (host, scope): (&str, &str),
    data: Option<Value>,
) {
    let Some((space, data)) = space_of(scope).zip(data) else {
        return;
    };
    let change: Change = match serde_json::from_value(data) {
        Ok(change) => change,
        Err(error) => return tracing::warn!(%error, space, "a decoration change did not decode"),
    };
    let reception = hub.edit(|state| {
        let slot = state.host_mut(host)?;
        Some(slot.slots.hear(space, change))
    });
    if reception == Some(Reception::ReadAgain) {
        follow(hub, (host, scope));
    }
}

pub(crate) fn forget(
    hub: &Hub,
    (host, scope): (&str, &str),
) {
    if let Some(space) = space_of(scope) {
        hub.edit(|state| forget_on(state, (host, space)));
    }
}

fn forget_on(
    state: &mut State,
    (host, space): (&str, &str),
) {
    let Some(slot) = state.host_mut(host) else {
        return;
    };
    slot.slots.forget_space(space);
}

fn open(
    state: &State,
    (host, space): (&str, &str),
) -> Option<daemonapi::Client> {
    let slot = state.hosts.iter().find(|slot| slot.spec.id == host)?;
    slot.slots.open_space(space);
    Some(slot.client.clone())
}

async fn read(
    hub: &Hub,
    client: &daemonapi::Client,
    (host, space): (&str, &str),
) {
    while load(hub, client, (host, space)).await == Some(Reception::ReadAgain) {}
}

async fn load(
    hub: &Hub,
    client: &daemonapi::Client,
    (host, space): (&str, &str),
) -> Option<Reception> {
    let Some(snapshot) = fetch(client, space).await else {
        hub.edit(|state| unread_on(state, (host, space)));
        return None;
    };
    hub.edit(|state| {
        let slot = state.host_mut(host)?;
        Some(slot.slots.load(space, snapshot))
    })
}

fn unread_on(
    state: &mut State,
    (host, space): (&str, &str),
) {
    if let Some(slot) = state.host_mut(host) {
        slot.slots.unread(space);
    }
}

async fn fetch(
    client: &daemonapi::Client,
    space: &str,
) -> Option<SnapshotView> {
    let answer = client.send(Call::get(Route::decorations(space))).await;
    let data = answer
        .inspect_err(|error| tracing::warn!(%error, space, "decorations were not read"))
        .ok()?;
    serde_json::from_value(data)
        .inspect_err(|error| tracing::warn!(%error, space, "decorations did not decode"))
        .ok()
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;
    use std::time::Duration;

    use daemonapi::FakeDaemon;

    use crate::slots::{Target, TargetKind};
    use crate::test_support::rigs::stream_rig::*;

    const PATH: &str = "/v1/spaces/p/decorations";
    const DRAWN_DEADLINE: Duration = Duration::from_secs(5);
    const SPACE_GONE: &str =
        r#"{"t":"entity","scope":"spaces","kind":"space","id":"p","v":2,"gone":true}"#;
    const SPACE_SUB: &str = r#"{"op":"sub","scope":"space:p"}"#;

    fn entries(
        revision: u64,
        text: &str,
    ) -> String {
        format!(
            r#"{{"revision":{revision},"entries":[{{"owner":"git","space":"p","targetKind":"thread","targetId":"t","surface":"row.badges","items":[{{"kind":"badge","data":{{"text":"{text}"}}}}]}}]}}"#
        )
    }

    fn removed(revision: u64) -> String {
        format!(
            r#"{{"t":"signal","scope":"space:p","kind":"decorations.changed","data":{{"revision":{revision},"removed":[{{"owner":"git","space":"p","target":{{"kind":"thread","id":"t"}},"surface":"row.badges"}}]}}}}"#
        )
    }

    async fn subscribed(peer: &mut Peer) {
        peer.frames.send(READY.into()).await.unwrap();
        peer.frames.send(project("p")).await.unwrap();
        peer.frames.send(SYNCED.into()).await.unwrap();
        while peer.requests.recv().await.unwrap() != SPACE_SUB {}
    }

    async fn drawn(
        rig: &Rig,
        expected: &[&str],
    ) {
        let listed = rig.until(|state| {
            let thread = Target::new(TargetKind::Thread, "t");
            let held = state.hosts[0].slots.items("p", &thread, "row.badges");
            held.len() == expected.len()
                && held
                    .iter()
                    .zip(expected)
                    .all(|(badge, text)| badge.data["text"] == *text)
        });
        tokio::time::timeout(DRAWN_DEADLINE, listed)
            .await
            .expect("the decorations are drawn");
    }

    #[tokio::test(start_paused = true)]
    async fn a_subscribed_space_reads_its_decorations_and_follows_their_changes() {
        let daemon = FakeDaemon::shared();
        daemon.ok("GET", PATH, &entries(1, "M"));
        let (connection, mut peer) = pair();
        let rig = start_on(vec![connection], Arc::clone(&daemon));
        subscribed(&mut peer).await;
        drawn(&rig, &["M"]).await;
        peer.frames.send(removed(2)).await.unwrap();
        drawn(&rig, &[]).await;
        daemon.ok("GET", PATH, &entries(9, "A"));
        peer.frames.send(removed(5)).await.unwrap();
        drawn(&rig, &["A"]).await;
        peer.frames.send(SPACE_GONE.into()).await.unwrap();
        drawn(&rig, &[]).await;
    }

    #[tokio::test(start_paused = true)]
    async fn a_failed_read_is_read_again_on_the_next_change_heard() {
        let daemon = FakeDaemon::shared();
        daemon.answer(("GET", PATH), 500, r#"{"success":false,"error":"busy"}"#);
        let (connection, mut peer) = pair();
        let rig = start_on(vec![connection], Arc::clone(&daemon));
        subscribed(&mut peer).await;
        while daemon.seen().iter().all(|seen| seen.path != PATH) {
            tokio::task::yield_now().await;
        }
        daemon.ok("GET", PATH, &entries(3, "A"));
        peer.frames.send(removed(2)).await.unwrap();
        drawn(&rig, &["A"]).await;
    }
}
