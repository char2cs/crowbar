use std::collections::BTreeSet;

use protocol::{Contribution, ExtensionId, SlotItems};
use serde::de::DeserializeOwned;

use crate::extensions::declaration::views::entry_view::EntryView;
use crate::model::live::HostSlot;
use crate::slots::{Decoration, DecorationKind, OwnerOrder, Target, TargetKind};

pub(crate) struct Pushed<'a> {
    slot: &'a HostSlot,
    space: &'a str,
    thread: Target,
    off: BTreeSet<String>,
    order: OwnerOrder,
}

impl<'a> Pushed<'a> {
    pub(crate) fn new(
        slot: &'a HostSlot,
        space: &'a str,
        thread: &str,
    ) -> Self {
        let rows = slot.extensions.rows();
        let entries = slot.extensions.entries();
        Self {
            order: OwnerOrder::of(entries.iter().map(|entry| entry.id.as_str())),
            slot,
            space,
            thread: Target::new(TargetKind::Thread, thread),
            off: rows
                .into_iter()
                .filter(|row| !row.enabled())
                .map(|row| row.id)
                .collect(),
        }
    }

    pub(crate) fn entries(&self) -> Vec<EntryView> {
        let entries = self.slot.extensions.entries();
        entries
            .into_iter()
            .filter(|entry| !self.off.contains(&entry.id))
            .collect()
    }

    pub(crate) fn on<T: DeserializeOwned>(
        &self,
        surface: &str,
        kind: DecorationKind,
    ) -> SlotItems<T> {
        let pushed = self.slot.slots.items(self.space, &self.thread, surface);
        let shown = self
            .order
            .arranged(pushed)
            .into_iter()
            .filter(|decoration| decoration.kind == kind && !self.off.contains(&decoration.owner));
        SlotItems(shown.filter_map(contribution).collect())
    }
}

fn contribution<T: DeserializeOwned>(decoration: Decoration) -> Option<Contribution<T>> {
    Some(Contribution {
        extension_id: ExtensionId::new(&decoration.owner).ok()?,
        item: serde_json::from_value(decoration.data).ok()?,
    })
}

#[cfg(test)]
mod tests {
    use protocol::Chip;
    use serde_json::json;

    use super::*;
    use crate::slots::SnapshotView;
    use crate::test_support::state;

    const SURFACE: &str = "thread-header.chips";

    fn chip_of(owner: &str) -> serde_json::Value {
        let chip = json!({"kind": "chip", "data": {"segments": [{"text": "a", "tone": "muted"}]}});
        json!({"owner": owner, "targetKind": "thread", "targetId": "hc",
            "surface": SURFACE, "items": [chip]})
    }

    #[test]
    fn a_threads_items_come_in_the_extensions_install_order() {
        let (state, _) = state();
        let slot = &state.hosts[0];
        let entries = ["aa", "git", "zz"].map(chip_of);
        let snapshot: SnapshotView =
            serde_json::from_value(json!({"revision": 1, "entries": entries})).unwrap();
        slot.slots.open_space("p");
        slot.slots.load("p", snapshot);
        let pushed = Pushed {
            order: OwnerOrder::of(["git", "zz", "aa"]),
            ..Pushed::new(slot, "p", "hc")
        };
        let kept: SlotItems<Chip> = pushed.on(SURFACE, DecorationKind::Chip);
        let owners: Vec<&str> = kept
            .0
            .iter()
            .map(|held| held.extension_id.as_str())
            .collect();
        assert_eq!(owners, ["git", "zz", "aa"]);
    }

    #[test]
    fn only_the_decodings_of_the_asked_kind_that_read_as_the_asked_type_are_kept() {
        let (state, _) = state();
        let slot = &state.hosts[0];
        let chip = json!({"segments": [{"text": "a", "tone": "muted"}]});
        let items = [
            json!({"kind": "chip", "data": chip}),
            json!({"kind": "chip", "data": {"segments": 3}}),
            json!({"kind": "badge", "data": chip}),
        ];
        let entry = json!({"owner": "git", "targetKind": "thread", "targetId": "hc",
            "surface": SURFACE, "items": items});
        let snapshot: SnapshotView =
            serde_json::from_value(json!({"revision": 1, "entries": [entry]})).unwrap();
        slot.slots.open_space("p");
        slot.slots.load("p", snapshot);
        let pushed = Pushed::new(slot, "p", "hc");
        let kept: SlotItems<Chip> = pushed.on(SURFACE, DecorationKind::Chip);
        assert_eq!(kept.0.len(), 1);
    }
}
