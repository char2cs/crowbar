use std::collections::{BTreeMap, BTreeSet};

use serde_json::Value;

use crate::extensions::change::Change;
use crate::extensions::desired::Desired;
use crate::extensions::entry_view::EntryView;
use crate::extensions::grant_view::GrantView;
use crate::extensions::reception::Reception;
use crate::extensions::record_view::RecordView;
use crate::extensions::row::Row;
use crate::extensions::safe_mode_view::SafeModeView;
use crate::extensions::snapshot::Snapshot;
use crate::extensions::stage::Stage;

type SettingSlot = (String, Option<String>);

#[derive(Debug, Default)]
pub(crate) struct Registry {
    pub(super) cursor: u64,
    pub(super) stage: Stage,
    pub(super) entries: Vec<EntryView>,
    pub(super) records: Vec<RecordView>,
    pub(super) grants: Vec<GrantView>,
    pub(super) settings: BTreeMap<SettingSlot, Value>,
    pub(super) failures: BTreeMap<String, String>,
    pub(super) safe_mode: SafeModeView,
}

impl Registry {
    pub(crate) fn read_again(&mut self) {
        if matches!(self.stage, Stage::Live) {
            self.stage = Stage::default();
        }
    }

    pub(crate) fn load(
        &mut self,
        snapshot: Snapshot,
    ) -> Vec<String> {
        let held = match std::mem::replace(&mut self.stage, Stage::Live) {
            Stage::Reading(held) => held,
            Stage::Live => Vec::new(),
        };
        self.cursor = snapshot.contributions.cursor;
        self.entries = snapshot.contributions.extensions;
        self.records = snapshot.records;
        self.safe_mode = snapshot.safe_mode;
        self.grants = snapshot.grants;
        self.settings = snapshot
            .settings
            .iter()
            .map(|view| (view.slot(), view.decoded()))
            .collect();
        let wanted: BTreeSet<String> = held
            .into_iter()
            .filter_map(|change| self.hear_live(change))
            .collect();
        wanted.into_iter().collect()
    }

    pub(crate) fn hear(
        &mut self,
        change: Change,
    ) -> Reception {
        match &mut self.stage {
            Stage::Reading(held) => {
                held.push(change);
                Reception::Held
            },
            Stage::Live => self
                .hear_live(change)
                .map_or(Reception::Stale, Reception::Refetch),
        }
    }

    fn hear_live(
        &mut self,
        change: Change,
    ) -> Option<String> {
        (change.cursor > self.cursor).then(|| {
            self.cursor = change.cursor;
            change.id
        })
    }

    pub(crate) fn refetched(
        &mut self,
        id: &str,
        snapshot: Snapshot,
    ) {
        let entry = snapshot
            .contributions
            .extensions
            .into_iter()
            .find(|entry| entry.id == id);
        self.replace_entry(id, entry);
        let record = snapshot.records.into_iter().find(|record| record.id == id);
        self.replace_record(id, record);
        self.grants.retain(|grant| grant.extension != id);
        self.grants.extend(
            snapshot
                .grants
                .into_iter()
                .filter(|grant| grant.extension == id),
        );
    }

    fn replace_record(
        &mut self,
        id: &str,
        record: Option<RecordView>,
    ) {
        let Some(record) = record else {
            self.records.retain(|held| held.id != id);
            return;
        };
        match self.records.iter_mut().find(|held| held.id == id) {
            Some(slot) => *slot = record,
            None => self.records.push(record),
        }
    }

    fn replace_entry(
        &mut self,
        id: &str,
        entry: Option<EntryView>,
    ) {
        let Some(entry) = entry else {
            self.entries.retain(|held| held.id != id);
            return;
        };
        match self.entries.iter_mut().find(|held| held.id == id) {
            Some(slot) => *slot = entry,
            None => self.entries.push(entry),
        }
    }

    pub(crate) fn entries(&self) -> Vec<EntryView> {
        self.entries.clone()
    }

    pub(crate) fn rows(&self) -> Vec<Row> {
        self.records
            .iter()
            .filter(|record| record.desired != Desired::Uninstalling)
            .map(|record| {
                let name = self
                    .entries
                    .iter()
                    .find(|entry| entry.id == record.id)
                    .map(|entry| entry.name.as_str())
                    .filter(|name| !name.is_empty());
                let grants = self
                    .grants
                    .iter()
                    .filter(|grant| grant.extension == record.id)
                    .cloned()
                    .collect();
                Row::of(record, name, grants, self.failures.get(&record.id))
            })
            .collect()
    }

    pub(crate) fn setting(
        &self,
        key: &str,
        space: Option<&str>,
    ) -> Option<Value> {
        let slot = (key.to_owned(), space.map(str::to_owned));
        self.settings.get(&slot).cloned()
    }

    pub(crate) fn blamed(&self) -> Vec<String> {
        self.safe_mode.blamed.clone()
    }

    pub(crate) fn safe_mode_active(&self) -> bool {
        self.safe_mode.active
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::extensions::contributions_view::ContributionsView;

    fn snapshot(cursor: u64) -> Snapshot {
        let text = format!(r#"{{"cursor":{cursor}}}"#);
        Snapshot {
            contributions: serde_json::from_str::<ContributionsView>(&text).unwrap(),
            records: Vec::new(),
            safe_mode: SafeModeView::default(),
            grants: Vec::new(),
            settings: Vec::new(),
        }
    }

    fn change(
        cursor: u64,
        id: &str,
    ) -> Change {
        Change {
            cursor,
            id: id.to_owned(),
        }
    }

    #[test]
    fn changes_heard_while_reading_replay_after_the_snapshot_and_only_newer_ones_refetch() {
        let mut registry = Registry::default();
        let heard = [
            registry.hear(change(4, "old")),
            registry.hear(change(6, "dw")),
            registry.hear(change(7, "dw")),
            registry.hear(change(8, "git")),
        ];
        assert!(heard.iter().all(|reception| *reception == Reception::Held));
        assert_eq!(registry.load(snapshot(5)), ["dw", "git"]);
    }

    #[test]
    fn a_live_registry_hears_each_change_once_and_holds_again_after_a_reconnect() {
        let mut registry = Registry::default();
        registry.load(snapshot(5));
        let heard = [
            registry.hear(change(6, "git")),
            registry.hear(change(6, "git")),
            registry.hear(change(3, "git")),
        ];
        let refetch = Reception::Refetch("git".to_owned());
        assert_eq!(heard, [refetch, Reception::Stale, Reception::Stale]);
        registry.read_again();
        assert_eq!(registry.hear(change(9, "git")), Reception::Held);
        assert_eq!(registry.load(snapshot(8)), ["git"]);
    }
}
