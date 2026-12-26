use std::collections::BTreeMap;

use crate::slots::marking::decoration::Decoration;
use crate::slots::marking::target::Target;
use crate::slots::marking::target_kind::TargetKind;
use crate::slots::slot_sync::change::Change;
use crate::slots::slot_sync::reception::Reception;
use crate::slots::slot_sync::space_sync::SpaceSync;
use crate::slots::views::entry_view::EntryView;
use crate::slots::views::item_view::ItemView;
use crate::slots::views::key_view::KeyView;
use crate::slots::views::snapshot_view::SnapshotView;

type Owners = BTreeMap<String, Vec<Decoration>>;
type Surfaces = BTreeMap<String, Owners>;

#[derive(Debug, Default)]
pub(crate) struct SpaceSlots {
    revision: u64,
    sync: SpaceSync,
    entries: BTreeMap<Target, Surfaces>,
}

impl SpaceSlots {
    pub(crate) fn read_again(&mut self) {
        self.sync = SpaceSync::default();
    }

    pub(crate) fn unread(&mut self) {
        self.sync = SpaceSync::Unread;
    }

    pub(crate) fn load(
        &mut self,
        snapshot: SnapshotView,
    ) -> Reception {
        let held = match std::mem::replace(&mut self.sync, SpaceSync::Live) {
            SpaceSync::Reading(held) => held,
            SpaceSync::Live | SpaceSync::Unread => Vec::new(),
        };
        self.revision = snapshot.revision;
        self.entries.clear();
        snapshot
            .entries
            .into_iter()
            .for_each(|entry| self.put_entry(entry));
        held.into_iter()
            .map(|change| self.hear_live(change))
            .find(|reception| *reception == Reception::ReadAgain)
            .unwrap_or(Reception::Applied)
    }

    pub(crate) fn hear(
        &mut self,
        change: Change,
    ) -> Reception {
        match &mut self.sync {
            SpaceSync::Reading(held) => {
                held.push(change);
                Reception::Held
            },
            SpaceSync::Live => self.hear_live(change),
            SpaceSync::Unread => {
                self.sync = SpaceSync::Reading(vec![change]);
                Reception::ReadAgain
            },
        }
    }

    pub(crate) fn items(
        &self,
        target: &Target,
        surface: &str,
    ) -> Vec<Decoration> {
        self.entries
            .get(target)
            .and_then(|surfaces| surfaces.get(surface))
            .into_iter()
            .flat_map(|owners| owners.values().flatten().cloned())
            .collect()
    }

    fn hear_live(
        &mut self,
        change: Change,
    ) -> Reception {
        if change.revision <= self.revision {
            return Reception::Stale;
        }
        if change.revision != self.revision + 1 {
            self.read_again();
            return Reception::ReadAgain;
        }
        self.revision = change.revision;
        for key in &change.removed {
            self.remove(key);
        }
        for entry in change.changed {
            self.set(&entry.key, entry.items);
        }
        Reception::Applied
    }

    fn put_entry(
        &mut self,
        entry: EntryView,
    ) {
        let Some(kind) = TargetKind::parse(&entry.target_kind) else {
            return;
        };
        let target = Target::new(kind, &entry.target_id);
        self.put((target, &entry.surface, &entry.owner), entry.items);
    }

    fn set(
        &mut self,
        key: &KeyView,
        items: Vec<ItemView>,
    ) {
        let Some(target) = key.target.target() else {
            return;
        };
        self.put((target, &key.surface, &key.owner), items);
    }

    fn remove(
        &mut self,
        key: &KeyView,
    ) {
        let Some(target) = key.target.target() else {
            return;
        };
        self.take(&target, (&key.surface, &key.owner));
    }

    fn put(
        &mut self,
        (target, surface, owner): (Target, &str, &str),
        items: Vec<ItemView>,
    ) {
        let decorations: Vec<_> = items
            .into_iter()
            .filter_map(|item| item.decoration(owner))
            .collect();
        if decorations.is_empty() {
            self.take(&target, (surface, owner));
            return;
        }
        let surfaces = self.entries.entry(target).or_default();
        let owners = surfaces.entry(surface.to_owned()).or_default();
        owners.insert(owner.to_owned(), decorations);
    }

    fn take(
        &mut self,
        target: &Target,
        (surface, owner): (&str, &str),
    ) {
        let Some(surfaces) = self.entries.get_mut(target) else {
            return;
        };
        if let Some(owners) = surfaces.get_mut(surface) {
            owners.remove(owner);
        }
        surfaces.retain(|_, owners| !owners.is_empty());
        if surfaces.is_empty() {
            self.entries.remove(target);
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::slots::marking::target_kind::TargetKind;

    const FILLED: &str = r#"[
        {"owner":"git","targetKind":"file","targetId":"a.go","surface":"row.badges","items":[{"kind":"badge","data":{"text":"M"}},{"kind":"sparkle"}]},
        {"owner":"git","targetKind":"hologram","targetId":"x","surface":"row.badges","items":[{"kind":"badge"}]}
    ]"#;
    const FILE: &str = r#"{"kind":"file","id":"a.go"}"#;
    const HOLOGRAM: &str = r#"{"kind":"hologram","id":"a.go"}"#;
    const SPARKLE: &str = r#"{"kind":"sparkle"}"#;

    #[derive(Clone, Copy)]
    enum Step {
        Load(u64),
        LoadFilled(u64),
        Set(u64, &'static str, &'static str),
        Remove(u64, &'static str),
        SetUnknownItem(u64),
        SetUnknownTarget(u64),
        ReadAgain,
        Fail,
    }

    fn key(
        owner: &str,
        target: &str,
    ) -> String {
        format!(r#"{{"owner":"{owner}","space":"s","target":{target},"surface":"row.badges"}}"#)
    }

    fn set(
        revision: u64,
        (owner, target): (&str, &str),
        item: &str,
    ) -> Change {
        let key = key(owner, target);
        let text =
            format!(r#"{{"revision":{revision},"changed":[{{"key":{key},"items":[{item}]}}]}}"#);
        serde_json::from_str(&text).unwrap()
    }

    fn remove(
        revision: u64,
        owner: &str,
    ) -> Change {
        let key = key(owner, FILE);
        let text = format!(r#"{{"revision":{revision},"removed":[{key}]}}"#);
        serde_json::from_str(&text).unwrap()
    }

    fn snapshot(
        revision: u64,
        entries: &str,
    ) -> SnapshotView {
        let text = format!(r#"{{"revision":{revision},"entries":{entries}}}"#);
        serde_json::from_str(&text).unwrap()
    }

    fn badge(text: &str) -> String {
        format!(r#"{{"kind":"badge","data":{{"text":"{text}"}}}}"#)
    }

    fn play(
        slots: &mut SpaceSlots,
        step: Step,
    ) -> Option<Reception> {
        let heard = match step {
            Load(revision) => return Some(slots.load(snapshot(revision, "[]"))),
            LoadFilled(revision) => return Some(slots.load(snapshot(revision, FILLED))),
            Step::ReadAgain => {
                slots.read_again();
                return None;
            },
            Step::Fail => {
                slots.unread();
                return None;
            },
            Set(revision, owner, text) => set(revision, (owner, FILE), &badge(text)),
            Remove(revision, owner) => remove(revision, owner),
            SetUnknownItem(revision) => set(revision, ("git", FILE), SPARKLE),
            SetUnknownTarget(revision) => set(revision, ("git", HOLOGRAM), SPARKLE),
        };
        Some(slots.hear(heard))
    }

    fn texts(slots: &SpaceSlots) -> Vec<String> {
        let file = Target::new(TargetKind::File, "a.go");
        slots
            .items(&file, "row.badges")
            .iter()
            .map(|decoration| format!("{}:{}", decoration.owner, decoration.data["text"]))
            .collect()
    }

    struct Case {
        name: &'static str,
        steps: &'static [Step],
        receptions: &'static [Reception],
        texts: &'static [&'static str],
    }

    use Reception::{Applied, Held, ReadAgain, Stale};
    use Step::{Load, LoadFilled, Remove, Set, SetUnknownItem, SetUnknownTarget};

    const CASES: &[Case] = &[
        Case {
            name: "a failed read drops what it held and the next change asks once",
            steps: &[
                Set(2, "git", "lost"),
                Step::Fail,
                Set(3, "git", "A"),
                Set(4, "git", "B"),
                Load(3),
            ],
            receptions: &[Held, ReadAgain, Held, Applied],
            texts: &["git:\"B\""],
        },
        Case {
            name: "a snapshot fills the store and skips unknown cases",
            steps: &[LoadFilled(3)],
            receptions: &[Applied],
            texts: &["git:\"M\""],
        },
        Case {
            name: "deltas at or below the snapshot revision are dropped",
            steps: &[
                Load(5),
                Set(4, "git", "A"),
                Set(5, "git", "A"),
                Set(6, "git", "A"),
            ],
            receptions: &[Applied, Stale, Stale, Applied],
            texts: &["git:\"A\""],
        },
        Case {
            name: "a skipped revision asks once and holds the rest for the snapshot",
            steps: &[
                Load(5),
                Set(7, "git", "A"),
                Set(8, "git", "B"),
                Set(9, "git", "C"),
                Load(8),
            ],
            receptions: &[Applied, ReadAgain, Held, Held, Applied],
            texts: &["git:\"C\""],
        },
        Case {
            name: "deltas heard before the snapshot replay above its revision",
            steps: &[Set(2, "git", "old"), Set(3, "git", "new"), Load(2)],
            receptions: &[Held, Held, Applied],
            texts: &["git:\"new\""],
        },
        Case {
            name: "a gap between the snapshot and a held delta asks again",
            steps: &[Set(9, "git", "far"), Load(2), Set(10, "git", "x")],
            receptions: &[Held, ReadAgain, Held],
            texts: &[],
        },
        Case {
            name: "a removal empties one owner and leaves the other",
            steps: &[
                Load(1),
                Set(2, "git", "M"),
                Set(3, "other", "N"),
                Remove(4, "git"),
            ],
            receptions: &[Applied, Applied, Applied, Applied],
            texts: &["other:\"N\""],
        },
        Case {
            name: "the last removal leaves nothing behind",
            steps: &[Load(1), Set(2, "git", "M"), Remove(3, "git")],
            receptions: &[Applied, Applied, Applied],
            texts: &[],
        },
        Case {
            name: "a set with only unknown items clears the entry",
            steps: &[Load(1), Set(2, "git", "M"), SetUnknownItem(3)],
            receptions: &[Applied, Applied, Applied],
            texts: &[],
        },
        Case {
            name: "an unknown target kind is ignored",
            steps: &[Load(1), SetUnknownTarget(2)],
            receptions: &[Applied, Applied],
            texts: &[],
        },
        Case {
            name: "reading again keeps what was drawn and holds new deltas",
            steps: &[
                Load(1),
                Set(2, "git", "M"),
                Step::ReadAgain,
                Set(3, "git", "N"),
            ],
            receptions: &[Applied, Applied, Held],
            texts: &["git:\"M\""],
        },
        Case {
            name: "the snapshot after a reconnect replaces what was drawn",
            steps: &[
                Load(1),
                Set(2, "git", "M"),
                Step::ReadAgain,
                Set(3, "git", "N"),
                Load(3),
            ],
            receptions: &[Applied, Applied, Held, Applied],
            texts: &[],
        },
    ];

    #[test]
    fn snapshots_and_deltas_converge_whatever_order_they_arrive_in() {
        for case in CASES {
            let mut slots = SpaceSlots::default();
            let heard: Vec<_> = case
                .steps
                .iter()
                .filter_map(|step| play(&mut slots, *step))
                .collect();
            assert_eq!(heard, case.receptions, "{}", case.name);
            assert_eq!(texts(&slots), case.texts, "{}", case.name);
            let held = usize::from(!case.texts.is_empty());
            assert_eq!(slots.entries.len(), held, "{}", case.name);
        }
    }
}
