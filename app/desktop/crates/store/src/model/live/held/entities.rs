mod entity_change;
mod entity_error;
mod entity_kind;
pub(crate) mod records;
mod table;
pub(crate) mod tree;

pub(crate) use entity_error::EntityError;
pub(crate) use entity_kind::EntityKind;
pub(crate) use records::folder::folder_record::FolderRecord;
pub(crate) use records::folder::folder_state_kind::FolderStateKind;
pub(crate) use records::operation::operation_record::OperationRecord;
pub(crate) use records::operation::operation_state::OperationState;
pub(crate) use records::space_record::SpaceRecord;
pub(crate) use records::thread::thread_record::ThreadRecord;
pub(crate) use records::thread::thread_state::ThreadState;

use std::collections::{HashMap, HashSet};
use std::path::PathBuf;

use daemonapi::Frame;

use crate::model::live::held::entities::entity_change::EntityChange;
use crate::model::live::held::entities::records::presence_record::PresenceRecord;
use crate::model::live::held::entities::table::Table;
use crate::model::live::held::entities::tree::tree_scopes::{TreeScopes, is_tree_scope};

pub(crate) use tree::tree_scopes::OPERATIONS_SCOPE;

pub(crate) const SPACES_SCOPE: &str = "spaces";

#[derive(Debug, Clone, Default)]
pub(crate) struct Entities {
    pub(crate) spaces: Table<SpaceRecord>,
    pub(crate) folders: Table<FolderRecord>,
    pub(crate) threads: Table<ThreadRecord>,
    pub(crate) operations: Table<OperationRecord>,
    pub(crate) presence: Table<PresenceRecord>,
    trees: TreeScopes,
    epoch: Option<String>,
    unread: Vec<String>,
    fresh: Option<HashSet<(EntityKind, String)>>,
    snapshot_rows: Vec<EntityChange>,
    synced: bool,
    departed: Vec<String>,
    departed_spaces: Vec<String>,
    departed_roots: HashMap<String, Option<PathBuf>>,
    heard: HashMap<(EntityKind, String), u64>,
}

impl Entities {
    pub(crate) fn synced(&self) -> bool {
        self.synced
    }

    pub(crate) fn unread(&self) -> &[String] {
        &self.unread
    }

    pub(crate) fn heard(
        &self,
        (kind, id): (EntityKind, &str),
    ) -> u64 {
        let record = (kind, id.to_owned());
        self.heard.get(&record).copied().unwrap_or_default()
    }

    pub(crate) fn begin_snapshot(&mut self) {
        self.fresh = Some(HashSet::new());
        self.snapshot_rows.clear();
    }

    pub(crate) fn abandon_snapshot(&mut self) -> bool {
        self.snapshot_rows.clear();
        self.trees.reopen_all();
        self.fresh.take().is_some()
    }

    pub(crate) fn apply(
        &mut self,
        frame: Frame,
    ) -> Vec<EntityError> {
        match frame {
            Frame::Ready { epoch } => self.new_epoch(epoch),
            Frame::Entity { ref scope, .. } if scope == SPACES_SCOPE || is_tree_scope(scope) => {
                return self.hear_entity(frame);
            },
            Frame::Synced { ref scope, .. } if is_tree_scope(scope) => self.tree_synced(scope),
            Frame::Closed { ref scope, .. } if is_tree_scope(scope) => self.tree_closed(scope),
            Frame::Synced { scope, unread } if scope == SPACES_SCOPE => {
                return self.finish(&unread);
            },
            _ => {},
        }
        Vec::new()
    }

    fn hear_entity(
        &mut self,
        frame: Frame,
    ) -> Vec<EntityError> {
        let change = match EntityChange::of(frame) {
            Some(Ok(change)) => change,
            Some(Err(error)) => return vec![error],
            None => return Vec::new(),
        };
        if change.scope == SPACES_SCOPE && self.fresh.is_some() {
            self.snapshot_rows.push(change);
            return Vec::new();
        }
        self.change(change).err().into_iter().collect()
    }

    fn new_epoch(
        &mut self,
        epoch: String,
    ) {
        if self.epoch.as_deref() == Some(epoch.as_str()) {
            return;
        }
        self.epoch = Some(epoch);
        self.spaces.void_versions();
        self.folders.void_versions();
        self.threads.void_versions();
        self.operations.void_versions();
    }

    fn change(
        &mut self,
        change: EntityChange,
    ) -> Result<(), EntityError> {
        self.hold_in_tree(&change);
        self.mark_fresh(change.kind, &change.id);
        *self
            .heard
            .entry((change.kind, change.id.clone()))
            .or_default() += 1;
        if change.gone {
            self.forget(change.kind, &change.id);
            return Ok(());
        }
        self.put(change)
    }

    fn put(
        &mut self,
        change: EntityChange,
    ) -> Result<(), EntityError> {
        let EntityChange {
            scope,
            kind,
            id,
            version,
            data,
            ..
        } = change;
        let Some(data) = data else {
            return Ok(());
        };
        let at = (id.as_str(), version);
        let read = match kind {
            EntityKind::Space => self.spaces.read(at, data),
            EntityKind::Folder => self.folders.read(at, data),
            EntityKind::Thread => self.threads.read(at, data),
            EntityKind::Operation => self.operations.read(at, data),
            EntityKind::Presence => self.presence.read(at, data),
        };
        read.map_err(|source| EntityError::Unreadable {
            scope,
            kind: kind.name().to_owned(),
            source,
        })
    }

    fn finish(
        &mut self,
        unread: &[String],
    ) -> Vec<EntityError> {
        let rows = std::mem::take(&mut self.snapshot_rows);
        let errors = rows
            .into_iter()
            .filter_map(|row| self.change(row).err())
            .collect();
        if let Some(fresh) = self.fresh.take() {
            self.prune(&fresh, unread);
        }
        self.unread = unread.to_vec();
        self.synced = true;
        errors
    }

    fn prune(
        &mut self,
        fresh: &HashSet<(EntityKind, String)>,
        unread: &[String],
    ) {
        let listed = |kind: EntityKind, id: &str| fresh.contains(&(kind, id.to_owned()));
        self.prune_spaces(|id| {
            listed(EntityKind::Space, id) || unread.iter().any(|name| name == id)
        });
        self.presence
            .retain(|id, _| listed(EntityKind::Presence, id));
    }
}

#[cfg(test)]
mod tests {
    use serde_json::{Value, json};

    use super::*;
    use crate::slots::{SlotStore, SnapshotView, Target, TargetKind};

    const WIRE: &str = include_str!("../../../../../../../testdata/wire.json");
    const UNSUBSCRIBED: [&str; 3] = ["chat:", "lsp:", "doc:"];
    const IGNORED: [&str; 9] = [
        "enabled",
        "rev",
        "leaseUntil",
        "version",
        "originKind",
        "originName",
        "attempt",
        "updatedAt",
        "detached",
    ];

    fn wire() -> Value {
        serde_json::from_str(WIRE).unwrap()
    }

    fn subscribed(case: &Value) -> bool {
        let wire = &case["wire"];
        let scope = wire["scope"].as_str().unwrap_or_default();
        let failed = wire["t"] == "error" || wire.get("problem").is_some();
        !failed && !UNSUBSCRIBED.iter().any(|kind| scope.starts_with(kind))
    }

    fn unread_keys(
        sent: &Value,
        held: &Value,
    ) -> Vec<String> {
        match (sent, held) {
            (Value::Object(sent), held) => sent
                .iter()
                .filter(|(key, _)| !IGNORED.contains(&key.as_str()))
                .flat_map(|(key, value)| match held.get(key) {
                    Some(held) => unread_keys(value, held),
                    None => vec![key.clone()],
                })
                .collect(),
            (Value::Array(sent), Value::Array(held)) => sent
                .iter()
                .zip(held)
                .flat_map(|(sent, held)| unread_keys(sent, held))
                .collect(),
            _ => Vec::new(),
        }
    }

    fn held_record(
        store: &Entities,
        (kind, id): (&str, &str),
    ) -> Option<Value> {
        let kind = EntityKind::parse(kind)?;
        let record = match kind {
            EntityKind::Space => serde_json::to_value(store.spaces.get(id)?),
            EntityKind::Folder => serde_json::to_value(store.folders.get(id)?),
            EntityKind::Thread => serde_json::to_value(store.threads.get(id)?),
            EntityKind::Operation => serde_json::to_value(store.operations.get(id)?),
            EntityKind::Presence => serde_json::to_value(store.presence.get(id)?),
        };
        record.ok()
    }

    fn check_case(case: &Value) {
        let name = &case["name"];
        let wire = &case["wire"];
        let mut store = Entities::default();
        let frame = Frame::decode(&wire.to_string()).unwrap();
        let errors = store.apply(frame);
        assert!(errors.is_empty(), "{name}: {errors:?}");
        let Some(data) = wire.get("data").filter(|_| wire["t"] == "entity") else {
            return;
        };
        let at = (wire["kind"].as_str().unwrap(), wire["id"].as_str().unwrap());
        let record = held_record(&store, at).unwrap_or_else(|| panic!("{name}: not held"));
        assert_eq!(unread_keys(data, &record), Vec::<String>::new(), "{name}");
    }

    #[test]
    fn every_frame_of_the_wire_contract_is_held_whole() {
        let wire = wire();
        let cases = wire["frames"].as_array().unwrap();
        cases
            .iter()
            .filter(|case| subscribed(case))
            .for_each(check_case);
    }

    #[test]
    fn the_wire_decorations_load() {
        let snapshot = wire()["rest"]["decorations"]["data"].clone();
        let snapshot: SnapshotView = serde_json::from_value(snapshot).unwrap();
        let slots = SlotStore::default();
        slots.open_space("s1");
        slots.load("s1", snapshot);
        let thread = Target::new(TargetKind::Thread, "t-ready");
        assert_eq!(slots.items("s1", &thread, "row.badges").len(), 1);
    }

    fn entity(
        kind: &str,
        id: &str,
        v: u64,
        data: Value,
    ) -> Frame {
        Frame::Entity {
            scope: SPACES_SCOPE.into(),
            kind: kind.into(),
            id: id.into(),
            v,
            data: Some(data),
            gone: false,
        }
    }

    fn synced(unread: &[&str]) -> Frame {
        Frame::Synced {
            scope: SPACES_SCOPE.into(),
            unread: unread.iter().map(|name| (*name).to_owned()).collect(),
        }
    }

    fn seen(store: &Entities) -> String {
        let spaces: Vec<&str> = store.spaces.values().map(|s| s.name.as_str()).collect();
        format!("synced={} spaces={spaces:?}", store.synced())
    }

    fn named(
        id: &str,
        name: &str,
    ) -> Value {
        json!({"id": id, "name": name})
    }

    fn landing(store: &mut Entities) {
        store.begin_snapshot();
        store.apply(entity("space", "p", 1, named("p", "A")));
    }

    fn abandoned(store: &mut Entities) {
        landing(store);
        store.abandon_snapshot();
    }

    fn landed(store: &mut Entities) {
        landing(store);
        store.apply(synced(&[]));
    }

    fn resnapshot(store: &mut Entities) {
        store.apply(entity("space", "r", 1, named("r", "kept")));
        store.apply(entity("space", "s", 1, named("s", "gone")));
        store.begin_snapshot();
        store.apply(synced(&["r"]));
    }

    fn older(store: &mut Entities) {
        store.apply(entity("space", "c", 5, named("c", "new")));
        store.apply(entity("space", "c", 4, named("c", "old")));
    }

    fn removed(store: &mut Entities) {
        older(store);
        let gone = Frame::decode(
            r#"{"t":"entity","scope":"spaces","kind":"space","id":"c","v":6,"gone":true}"#,
        );
        store.apply(gone.unwrap());
    }

    fn new_epoch(store: &mut Entities) {
        store.apply(Frame::Ready { epoch: "a".into() });
        store.apply(entity("space", "c", 9, named("c", "x")));
        store.apply(Frame::Ready { epoch: "b".into() });
        store.apply(entity("space", "c", 1, named("c", "y")));
    }

    fn unreadable(store: &mut Entities) {
        let errors = store.apply(entity("space", "c", 1, json!({"id": 7})));
        assert_eq!(errors.len(), 1);
    }

    fn unknown_kind(store: &mut Entities) {
        let errors = store.apply(entity("chat", "c", 1, json!({"id": "c"})));
        assert_eq!(errors.first().map(EntityError::kind), Some("chat"));
    }

    fn unreadable_in_a_snapshot(store: &mut Entities) {
        landed(store);
        store.begin_snapshot();
        store.apply(entity("space", "p", 2, json!({"id": 7})));
        let errors = store.apply(synced(&[]));
        assert_eq!(errors.len(), 1, "reported when the snapshot lands");
    }

    fn other_scope(store: &mut Entities) {
        store.apply(Frame::Synced {
            scope: "files:w".into(),
            unread: Vec::new(),
        });
    }

    type Case = (&'static str, fn(&mut Entities), &'static str);

    const CASES: [Case; 11] = [
        (
            "a snapshot's rows wait for its sync",
            landing,
            "synced=false spaces=[]",
        ),
        (
            "an abandoned snapshot lands none of its rows",
            abandoned,
            "synced=false spaces=[]",
        ),
        (
            "a snapshot lands and syncs",
            landed,
            r#"synced=true spaces=["A"]"#,
        ),
        (
            "a new snapshot drops what it leaves out but keeps unread spaces",
            resnapshot,
            r#"synced=true spaces=["kept"]"#,
        ),
        (
            "an older version is ignored",
            older,
            r#"synced=false spaces=["new"]"#,
        ),
        (
            "a removal forgets the row",
            removed,
            "synced=false spaces=[]",
        ),
        (
            "a new epoch accepts lower versions",
            new_epoch,
            r#"synced=false spaces=["y"]"#,
        ),
        (
            "an unreadable payload is reported",
            unreadable,
            "synced=false spaces=[]",
        ),
        (
            "an unknown kind is reported",
            unknown_kind,
            "synced=false spaces=[]",
        ),
        (
            "an unreadable row keeps the one held",
            unreadable_in_a_snapshot,
            r#"synced=true spaces=["A"]"#,
        ),
        (
            "another scope's sync is ignored",
            other_scope,
            "synced=false spaces=[]",
        ),
    ];

    #[test]
    fn frames_build_the_store_as_the_daemon_meant() {
        for (name, play, expected) in CASES {
            let mut store = Entities::default();
            play(&mut store);
            assert_eq!(seen(&store), expected, "{name}");
        }
    }
}
