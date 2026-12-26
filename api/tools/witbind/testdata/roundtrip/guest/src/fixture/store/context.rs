use crate::crowbar::extension::types::{Context, DeleteConsent, Origin};

const DEADLINE_MS: u64 = (1 << 40) | 123;

pub fn full() -> Context {
    Context {
        host_id: "host-1".into(),
        space_id: "space-1".into(),
        space_root: "/root".into(),
        folder_id: Some("fid".into()),
        folder_key: Some("fkey".into()),
        thread_id: Some("tid".into()),
        origin: Origin::Agent("claude".into()),
        caller: Some("ext-a".into()),
        deadline_ms: DEADLINE_MS,
        trace_id: "trace".into(),
        idempotency_key: Some("idem".into()),
        params: vec![("k".into(), "v".into()), ("k2".into(), "v2".into())],
        pending_thread_id: Some("pt".into()),
        retry_state: Some("{\"a\":1}".into()),
        consent: Some(DeleteConsent::DiscardWorkAtRisk),
        owned_folder: Some("owned".into()),
        cwd: Some("/cwd".into()),
        retry_of: Some("retry".into()),
    }
}

pub fn minimal(origin: Origin) -> Context {
    Context {
        host_id: String::new(),
        space_id: String::new(),
        space_root: String::new(),
        folder_id: None,
        folder_key: None,
        thread_id: None,
        origin,
        caller: None,
        deadline_ms: 0,
        trace_id: String::new(),
        idempotency_key: None,
        params: Vec::new(),
        pending_thread_id: None,
        retry_state: None,
        consent: Some(DeleteConsent::KeepWorkAtRisk),
        owned_folder: None,
        cwd: None,
        retry_of: None,
    }
}

pub fn all() -> Vec<Context> {
    vec![
        full(),
        minimal(Origin::User),
        minimal(Origin::Event("ev".into())),
        minimal(Origin::Page("pg".into())),
    ]
}
