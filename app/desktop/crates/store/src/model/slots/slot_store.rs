use std::collections::BTreeMap;
use std::sync::{Mutex, MutexGuard, PoisonError};

use crate::slots::marking::decoration::Decoration;
use crate::slots::marking::target::Target;
use crate::slots::slot_sync::change::Change;
use crate::slots::slot_sync::reception::Reception;
use crate::slots::space_slots::SpaceSlots;
use crate::slots::views::snapshot_view::SnapshotView;

#[derive(Debug, Default)]
pub struct SlotStore {
    spaces: Mutex<BTreeMap<String, SpaceSlots>>,
}

impl SlotStore {
    fn held(&self) -> MutexGuard<'_, BTreeMap<String, SpaceSlots>> {
        self.spaces.lock().unwrap_or_else(PoisonError::into_inner)
    }

    pub fn open_space(
        &self,
        space: &str,
    ) {
        self.held()
            .entry(space.to_owned())
            .or_default()
            .read_again();
    }

    pub fn forget_space(
        &self,
        space: &str,
    ) {
        self.held().remove(space);
    }

    pub fn unread(
        &self,
        space: &str,
    ) {
        if let Some(slots) = self.held().get_mut(space) {
            slots.unread();
        }
    }

    pub fn load(
        &self,
        space: &str,
        snapshot: SnapshotView,
    ) -> Reception {
        match self.held().get_mut(space) {
            Some(slots) => slots.load(snapshot),
            None => Reception::Stale,
        }
    }

    pub fn hear(
        &self,
        space: &str,
        change: Change,
    ) -> Reception {
        match self.held().get_mut(space) {
            Some(slots) => slots.hear(change),
            None => Reception::Stale,
        }
    }

    pub fn items(
        &self,
        space: &str,
        target: &Target,
        surface: &str,
    ) -> Vec<Decoration> {
        self.held()
            .get(space)
            .map_or_else(Vec::new, |slots| slots.items(target, surface))
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::slots::marking::target_kind::TargetKind;

    const ENTRIES: &str = r#"[{"owner":"git","targetKind":"thread","targetId":"t","surface":"row.subtitle","items":[{"kind":"subtitle","data":{"priority":1}}]}]"#;
    const KEY: &str = r#"{"owner":"git","space":"s","target":{"kind":"thread","id":"t"},"surface":"row.subtitle"}"#;

    #[derive(Clone, Copy)]
    enum Op {
        Open(&'static str),
        Forget(&'static str),
        Load(&'static str, u64),
        Remove(&'static str, u64),
    }

    fn snapshot(revision: u64) -> SnapshotView {
        let text = format!(r#"{{"revision":{revision},"entries":{ENTRIES}}}"#);
        serde_json::from_str(&text).unwrap()
    }

    fn removal(revision: u64) -> Change {
        let text = format!(r#"{{"revision":{revision},"removed":[{KEY}]}}"#);
        serde_json::from_str(&text).unwrap()
    }

    fn drawn(
        store: &SlotStore,
        space: &str,
    ) -> usize {
        let thread = Target::new(TargetKind::Thread, "t");
        store.items(space, &thread, "row.subtitle").len()
    }

    fn play(
        store: &SlotStore,
        op: Op,
    ) -> Option<Reception> {
        match op {
            Open(space) => store.open_space(space),
            Forget(space) => store.forget_space(space),
            Load(space, revision) => return Some(store.load(space, snapshot(revision))),
            Remove(space, revision) => return Some(store.hear(space, removal(revision))),
        }
        None
    }

    struct Case {
        name: &'static str,
        ops: &'static [Op],
        receptions: &'static [Reception],
        drawn: (usize, usize),
    }

    use Op::{Forget, Load, Open, Remove};
    use Reception::{Applied, Held, Stale};

    const CASES: &[Case] = &[
        Case {
            name: "a removal empties only its own space",
            ops: &[Open("s"), Open("o"), Load("s", 2), Remove("s", 3)],
            receptions: &[Applied, Applied],
            drawn: (0, 0),
        },
        Case {
            name: "reads are synchronous and per space",
            ops: &[Open("s"), Open("o"), Load("s", 2)],
            receptions: &[Applied],
            drawn: (1, 0),
        },
        Case {
            name: "an unopened space hears nothing",
            ops: &[Load("s", 1), Remove("s", 2)],
            receptions: &[Stale, Stale],
            drawn: (0, 0),
        },
        Case {
            name: "a forgotten space is dropped",
            ops: &[Open("s"), Load("s", 1), Forget("s"), Remove("s", 2)],
            receptions: &[Applied, Stale],
            drawn: (0, 0),
        },
        Case {
            name: "opening a space again keeps its decorations and holds what is heard",
            ops: &[
                Open("o"),
                Open("s"),
                Load("s", 2),
                Open("s"),
                Remove("s", 3),
            ],
            receptions: &[Applied, Held],
            drawn: (1, 0),
        },
    ];

    #[test]
    fn spaces_are_independent_and_keep_their_decorations_while_read_again() {
        for case in CASES {
            let store = SlotStore::default();
            let heard: Vec<_> = case.ops.iter().filter_map(|op| play(&store, *op)).collect();
            assert_eq!(heard, case.receptions, "{}", case.name);
            let in_spaces = (drawn(&store, "s"), drawn(&store, "o"));
            assert_eq!(in_spaces, case.drawn, "{}", case.name);
        }
    }
}
