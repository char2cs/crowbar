use std::collections::{BTreeMap, BTreeSet};

use serde_json::Value;

use crate::extensions::declaration::permissions::grant_view::GrantView;
use crate::extensions::declaration::views::entry_view::EntryView;
use crate::extensions::declaration::views::installed::Installed;
use crate::extensions::declaration::views::row::Row;
use crate::extensions::declaration::views::settings_page::record_view::RecordView;
use crate::extensions::declaration::views::settings_page::safe_mode_view::SafeModeView;
use crate::extensions::runtime::follow::change_feed::change::Change;
use crate::extensions::runtime::follow::handshake::reception::Reception;
use crate::extensions::runtime::follow::handshake::snapshot::Snapshot;
use crate::extensions::runtime::lifecycle::held_settings::HeldSettings;
use crate::extensions::runtime::lifecycle::state::desired::Desired;
use crate::extensions::runtime::lifecycle::state::stage::Stage;
use crate::slots::OwnerOrder;

#[derive(Debug, Default)]
pub(crate) struct Registry {
    pub(in crate::model::extensions) stage: Stage,
    pub(in crate::model::extensions) entries: Vec<EntryView>,
    pub(in crate::model::extensions) retired: Vec<EntryView>,
    pub(in crate::model::extensions) records: Vec<RecordView>,
    pub(in crate::model::extensions) grants: Vec<GrantView>,
    pub(in crate::model::extensions) settings: HeldSettings,
    pub(in crate::model::extensions) failures: BTreeMap<String, String>,
    pub(in crate::model::extensions) safe_mode: SafeModeView,
}

impl Registry {
    pub(crate) fn read_again(&mut self) {
        if matches!(self.stage, Stage::Live) {
            self.stage = Stage::Reading(Vec::new());
        }
    }

    pub(crate) fn is_unread(&self) -> bool {
        matches!(self.stage, Stage::Unread(_))
    }

    pub(crate) fn load(
        &mut self,
        snapshot: Snapshot,
    ) -> Vec<String> {
        let held = match std::mem::replace(&mut self.stage, Stage::Live) {
            Stage::Unread(held) | Stage::Reading(held) => held,
            Stage::Live => Vec::new(),
        };
        let before = std::mem::replace(&mut self.entries, snapshot.contributions.extensions);
        self.records = snapshot.records;
        for entry in before {
            self.retire(entry);
        }
        self.safe_mode = snapshot.safe_mode;
        self.grants = snapshot.grants;
        self.settings = HeldSettings::of(&snapshot.settings);
        let wanted: BTreeSet<String> = held.into_iter().map(|change| change.id).collect();
        wanted.into_iter().collect()
    }

    pub(crate) fn hear(
        &mut self,
        change: Change,
    ) -> Reception {
        match &mut self.stage {
            Stage::Unread(held) | Stage::Reading(held) => {
                held.push(change);
                Reception::Held
            },
            Stage::Live => Reception::Refetch(change.id),
        }
    }

    pub(crate) fn refetched(
        &mut self,
        id: &str,
        snapshot: Snapshot,
    ) {
        let read = snapshot.contributions.extensions;
        let order = OwnerOrder::of(read.iter().map(|entry| entry.id.as_str()));
        self.replace_entry(id, read.into_iter().find(|entry| entry.id == id));
        self.entries
            .sort_by(|left, right| order.place(&left.id).cmp(&order.place(&right.id)));
        let record = snapshot.records.into_iter().find(|record| record.id == id);
        self.replace_record(id, record);
        self.settings.replace(id, &snapshot.settings);
        self.grants.retain(|grant| grant.extension != id);
        self.grants.extend(
            snapshot
                .grants
                .into_iter()
                .filter(|grant| grant.extension == id),
        );
    }

    fn withdraw(
        &mut self,
        id: &str,
    ) {
        let Some(at) = self.entries.iter().position(|held| held.id == id) else {
            return;
        };
        let gone = self.entries.remove(at);
        self.retire(gone);
    }

    fn retire(
        &mut self,
        entry: EntryView,
    ) {
        let held = |other: &EntryView| other.id == entry.id;
        if self.entries.iter().any(held) {
            return;
        }
        self.retired.retain(|other| !held(other));
        self.retired.push(entry);
    }

    fn replace_record(
        &mut self,
        id: &str,
        record: Option<RecordView>,
    ) {
        let Some(record) = record else {
            self.records.retain(|held| held.id != id);
            self.retired.retain(|held| held.id != id);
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
            return self.withdraw(id);
        };
        match self.entries.iter_mut().find(|held| held.id == id) {
            Some(slot) => *slot = entry,
            None => self.entries.push(entry),
        }
    }

    pub(crate) fn entries(&self) -> Vec<EntryView> {
        self.entries.clone()
    }

    pub(crate) fn installed(&self) -> Vec<Installed> {
        self.rows().iter().map(|row| self.declared(row)).collect()
    }

    fn declared(
        &self,
        row: &Row,
    ) -> Installed {
        let named = |entry: &&EntryView| entry.id == row.id;
        if let Some(entry) = self.entries.iter().find(named) {
            return Installed::Declared(EntryView {
                name: row.name.clone(),
                ..entry.clone()
            });
        }
        let bare = EntryView {
            id: row.id.clone(),
            name: row.name.clone(),
            ..EntryView::default()
        };
        let Some(retired) = self.retired.iter().find(named) else {
            return Installed::Unread(bare);
        };
        Installed::Declared(EntryView {
            settings: retired.settings.clone(),
            settings_page: retired.settings_page.clone(),
            ..bare
        })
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
        self.settings.get(key, space).map(|held| held.value.clone())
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
    use crate::extensions::declaration::views::placement::contributions_view::ContributionsView;

    fn snapshot() -> Snapshot {
        Snapshot {
            contributions: serde_json::from_str::<ContributionsView>("{}").unwrap(),
            records: Vec::new(),
            safe_mode: SafeModeView::default(),
            grants: Vec::new(),
            settings: Vec::new(),
        }
    }

    fn change(id: &str) -> Change {
        Change { id: id.to_owned() }
    }

    fn changes_heard_while_reading_replay_once_per_extension_after_the_snapshot() {
        let mut registry = Registry::default();
        let heard = [
            registry.hear(change("git")),
            registry.hear(change("dw")),
            registry.hear(change("git")),
        ];
        assert!(heard.iter().all(|reception| *reception == Reception::Held));
        assert_eq!(registry.load(snapshot()), ["dw", "git"]);
    }

    fn listing(ids: &[&str]) -> Snapshot {
        let entries: Vec<_> = ids.iter().map(|id| format!(r#"{{"id":"{id}"}}"#)).collect();
        let text = format!(r#"{{"extensions":[{}]}}"#, entries.join(","));
        Snapshot {
            contributions: serde_json::from_str(&text).unwrap(),
            ..snapshot()
        }
    }

    fn an_extension_that_comes_back_takes_its_place_in_the_daemons_order_again() {
        let mut registry = Registry::default();
        registry.load(listing(&["git", "zz", "aa"]));
        registry.refetched("zz", listing(&["git", "aa"]));
        registry.refetched("zz", listing(&["git", "zz", "aa"]));
        let order: Vec<String> = registry
            .entries()
            .into_iter()
            .map(|entry| entry.id)
            .collect();
        assert_eq!(order, ["git", "zz", "aa"]);
    }

    fn a_live_registry_refetches_every_change_and_holds_again_after_a_reconnect() {
        let mut registry = Registry::default();
        registry.load(snapshot());
        let refetch = Reception::Refetch("git".to_owned());
        assert_eq!(registry.hear(change("git")), refetch);
        assert_eq!(registry.hear(change("git")), refetch);
        registry.read_again();
        assert_eq!(registry.hear(change("git")), Reception::Held);
        assert_eq!(registry.load(snapshot()), ["git"]);
    }

    const CASES: [fn(); 3] = [
        changes_heard_while_reading_replay_once_per_extension_after_the_snapshot,
        an_extension_that_comes_back_takes_its_place_in_the_daemons_order_again,
        a_live_registry_refetches_every_change_and_holds_again_after_a_reconnect,
    ];

    #[test]
    fn the_registry_follows_what_it_reads_and_hears() {
        for case in CASES {
            case();
        }
    }
}
