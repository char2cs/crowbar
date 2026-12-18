use std::collections::BTreeSet;

use protocol::{Contribution, ExtensionId, SlotItems};
use serde::de::DeserializeOwned;

use crate::extensions::declaration::views::entry_view::EntryView;
use crate::model::live::HostSlot;
use crate::slots::{Decoration, DecorationKind, Target, TargetKind};

pub(crate) struct Pushed<'a> {
    slot: &'a HostSlot,
    space: &'a str,
    thread: Target,
    off: BTreeSet<String>,
}

impl<'a> Pushed<'a> {
    pub(crate) fn new(
        slot: &'a HostSlot,
        space: &'a str,
        thread: &str,
    ) -> Self {
        let rows = slot.extensions.rows();
        Self {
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
        let shown = pushed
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
