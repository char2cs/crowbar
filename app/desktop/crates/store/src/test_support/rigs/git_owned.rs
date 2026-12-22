use std::sync::Arc;

use crate::extensions::HostExtensions;
use crate::model::live::{HostSpec, State};

pub(crate) fn git_owned_state() -> (State, Arc<HostExtensions>) {
    let client = daemonapi::Client::new(
        crate::test_support::git_daemon(),
        crate::test_support::local(),
    );
    let spec = HostSpec {
        id: "local".into(),
        name: "L".into(),
        endpoint: None,
    };
    let slot = crate::test_support::slot_on(spec, client);
    let extensions = Arc::clone(&slot.extensions);
    let mut state = State::new(vec![slot]);
    for frame in crate::test_support::frames() {
        state.apply("local", frame);
    }
    let owned = daemonapi::Frame::Entity {
        scope: "spaces".into(),
        kind: "folder".into(),
        id: "f".into(),
        v: 2,
        data: serde_json::from_str(
            r#"{"id":"f","projectId":"p","repoId":"r","name":"Stuff","owner":"git"}"#,
        )
        .ok(),
        gone: false,
    };
    state.apply("local", owned);
    (state, extensions)
}
