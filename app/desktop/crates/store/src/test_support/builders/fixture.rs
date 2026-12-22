use daemonapi::Frame;
use std::sync::Arc;

use protocol::HostId;

use crate::model::live::Entities;
use crate::model::live::HostSlot;
use crate::model::live::HostSpec;
use crate::model::live::State;

use crate::test_support::FakeDaemon;

const ROWS: [(&str, &str, &str); 8] = [
    (
        "space",
        "p",
        r#"{"id":"p","name":"Demo","root":"/home/demo","order":0}"#,
    ),
    (
        "thread",
        "hc",
        r#"{"thread":"hc","spaceId":"p","title":"Hello","createdAt":"2026-01-01T00:00:00Z"}"#,
    ),
    (
        "folder",
        "r",
        r#"{"id":"r","spaceId":"p","owner":"git","forThread":"rdo","style":{"titleFrom":"label","label":"crowbar"}}"#,
    ),
    (
        "thread",
        "rdo",
        r#"{"thread":"rdo","spaceId":"p","folderId":"r"}"#,
    ),
    (
        "folder",
        "b",
        r#"{"id":"b","spaceId":"p","parentId":"r","owner":"git","forThread":"bo","style":{"titleFrom":"thread","label":"feat"}}"#,
    ),
    (
        "thread",
        "bo",
        r#"{"thread":"bo","spaceId":"p","folderId":"b","title":"Idea","liveRunnerId":"run","createdAt":"2026-01-02T00:00:00Z"}"#,
    ),
    (
        "thread",
        "t",
        r#"{"thread":"t","spaceId":"p","folderId":"b","parentThreadId":"bo","title":"Thread","createdAt":"2026-01-03T00:00:00Z"}"#,
    ),
    (
        "folder",
        "f",
        r#"{"id":"f","spaceId":"p","parentId":"r","style":{"label":"Stuff"}}"#,
    ),
];

fn entity((kind, id, data): (&str, &str, &str)) -> Frame {
    let scope = match kind {
        "space" => "spaces",
        _ => "space:p",
    };
    Frame::Entity {
        scope: scope.into(),
        kind: kind.into(),
        id: id.into(),
        v: 1,
        data: serde_json::from_str(data).ok(),
        gone: false,
    }
}

pub(crate) fn frames() -> Vec<Frame> {
    let synced = Frame::Synced {
        scope: "spaces".into(),
        unread: Vec::new(),
    };
    let mut frames = vec![Frame::Ready { epoch: "e".into() }];
    frames.extend(ROWS.into_iter().map(entity));
    frames.push(synced);
    frames.push(Frame::Synced {
        scope: "space:p".into(),
        unread: Vec::new(),
    });
    frames
}

pub(crate) fn store_of(rows: &[(&str, &str, &str)]) -> Entities {
    let mut store = Entities::default();
    for row in rows {
        store.apply(entity(*row));
    }
    store
}

pub(crate) fn quiet() -> crate::model::live::ChangeSignal {
    Arc::new(|| ())
}

pub(crate) fn state() -> (State, Arc<FakeDaemon>) {
    let spec = HostSpec {
        id: "local".into(),
        name: "This computer".into(),
        endpoint: None,
    };
    state_on(spec)
}

pub(crate) fn slot_on(
    spec: HostSpec,
    client: daemonapi::Client,
) -> HostSlot {
    let extensions = Arc::new(crate::extensions::HostExtensions::new(
        client.clone(),
        crate::extensions::Changed::new(|_| {}),
    ));
    HostSlot::new(spec, client, extensions)
}

pub(crate) fn state_on(spec: HostSpec) -> (State, Arc<FakeDaemon>) {
    let daemon = FakeDaemon::shared();
    let client = daemonapi::Client::new(Arc::<FakeDaemon>::clone(&daemon), local());
    let id = spec.id.clone();
    let mut state = State::new(vec![slot_on(spec, client)]);
    for frame in frames() {
        state.apply(&id, frame);
    }
    (state, daemon)
}

pub(crate) fn local() -> HostId {
    HostId::new("local").unwrap_or_else(|error| panic!("local is a valid host id: {error}"))
}
