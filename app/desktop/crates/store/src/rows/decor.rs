use std::collections::{BTreeMap, BTreeSet};

use serde_json::Value;
use slotview::{Action, ActionState};

use crate::live::HostSlot;
use crate::live::IconCache;
use crate::slots::{Decoration, DecorationKind, SlotStore, Target};

const ACTIONS_SURFACE: &str = "row.actions";

pub(crate) struct Decor<'a> {
    pub(crate) icons: &'a IconCache,
    space: &'a str,
    slots: &'a SlotStore,
    off: BTreeSet<String>,
    names: BTreeMap<String, String>,
    declared: Vec<Action>,
}

impl<'a> Decor<'a> {
    pub(crate) fn of(
        slot: &'a HostSlot,
        space: &'a str,
        icons: &'a IconCache,
    ) -> Self {
        let rows = slot.extensions.rows();
        let off = rows
            .iter()
            .filter(|row| !row.enabled())
            .map(|row| row.id.clone())
            .collect();
        let names = rows.into_iter().map(|row| (row.id, row.name)).collect();
        Self {
            names,
            declared: crate::extensions::declared_row_actions(&slot.extensions.entries()),
            ..Self::new((space, &slot.slots, icons), off)
        }
    }

    pub(crate) fn new(
        (space, slots, icons): (&'a str, &'a SlotStore, &'a IconCache),
        off: BTreeSet<String>,
    ) -> Self {
        Self {
            icons,
            space,
            slots,
            off,
            names: BTreeMap::new(),
            declared: Vec::new(),
        }
    }

    pub(crate) fn is_off(
        &self,
        owner: &str,
    ) -> bool {
        self.off.contains(owner)
    }

    pub(crate) fn owner_name(
        &self,
        owner: &str,
    ) -> String {
        self.names
            .get(owner)
            .map_or_else(|| owner.to_owned(), Clone::clone)
    }

    pub(crate) fn actions(
        &self,
        targets: &[Target],
        owner: Option<&str>,
    ) -> Vec<Action> {
        let states: Vec<(String, ActionState)> = targets
            .iter()
            .flat_map(|target| self.items(target, ACTIONS_SURFACE))
            .filter(|decoration| decoration.kind == DecorationKind::Actions)
            .flat_map(|decoration| {
                let owner = decoration.owner;
                states_of(&decoration.data)
                    .into_iter()
                    .map(move |state| (owner.clone(), state))
            })
            .collect();
        self.declared
            .iter()
            .filter(|action| !self.is_off(&action.extension))
            .filter_map(|action| {
                let own: Vec<ActionState> = states
                    .iter()
                    .filter(|(extension, _)| *extension == action.extension)
                    .map(|(_, state)| state.clone())
                    .collect();
                Action::resolve_all(std::slice::from_ref(action), &own, owner)
                    .into_iter()
                    .next()
            })
            .collect()
    }

    pub(crate) fn items(
        &self,
        target: &Target,
        surface: &str,
    ) -> Vec<Decoration> {
        self.slots.items(self.space, target, surface)
    }
}

fn states_of(data: &Value) -> Vec<ActionState> {
    let listed = match data {
        Value::Array(_) => data.clone(),
        single => Value::Array(vec![single.clone()]),
    };
    ActionState::read_all(&listed.to_string()).unwrap_or_default()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_an_owner_in_the_off_set_is_off() {
        let slots = SlotStore::default();
        let icons = IconCache::default();
        let decor = Decor::new(("p", &slots, &icons), BTreeSet::from(["git".to_owned()]));
        assert!(decor.is_off("git"));
        assert!(!decor.is_off("user"));
    }

    const DECLARED: &str = r#"[
        {"id":"git.discard","placement":"hover","on":"stated","label":"Discard"},
        {"id":"git.import","placement":"hover","on":"owned","label":"Import"}
    ]"#;

    fn pushed() -> crate::slots::SnapshotView {
        serde_json::from_value(serde_json::json!({"revision": 1, "entries": [{
            "owner": "git", "targetKind": "folder", "targetId": "f", "surface": "row.actions",
            "items": [{"kind": "actions", "data": [{"id": "git.discard", "enabled": false}]}]
        }]}))
        .unwrap_or_else(|error| panic!("{error}"))
    }

    fn with_actions(off: BTreeSet<String>) -> Decor<'static> {
        let slots = Box::leak(Box::new(SlotStore::default()));
        let icons = Box::leak(Box::new(IconCache::default()));
        slots.open_space("p");
        slots.load("p", pushed());
        let declared = Action::read_all(DECLARED)
            .unwrap_or_default()
            .into_iter()
            .map(|action| action.of_extension("git", "Git"))
            .collect();
        Decor {
            declared,
            ..Decor::new(("p", slots, icons), off)
        }
    }

    fn shown(
        (target, owner): (&str, Option<&str>),
        off: BTreeSet<String>,
    ) -> Vec<(String, bool)> {
        let targets = [Target::new(crate::slots::TargetKind::Folder, target)];
        with_actions(off)
            .actions(&targets, owner)
            .into_iter()
            .map(|action| (action.id, action.enabled))
            .collect()
    }

    fn listed(pairs: &[(&str, bool)]) -> Vec<(String, bool)> {
        pairs
            .iter()
            .map(|(id, enabled)| ((*id).to_owned(), *enabled))
            .collect()
    }

    #[test]
    fn actions_are_the_declared_items_shown_by_owner_and_pushed_state() {
        let off = BTreeSet::from(["git".to_owned()]);
        let both = listed(&[("git.discard", false), ("git.import", true)]);
        assert_eq!(shown(("f", Some("git")), BTreeSet::new()), both, "both");
        let stated = listed(&[("git.discard", false)]);
        assert_eq!(shown(("f", None), BTreeSet::new()), stated, "no owner");
        let owned = listed(&[("git.import", true)]);
        assert_eq!(
            shown(("g", Some("git")), BTreeSet::new()),
            owned,
            "no state"
        );
        assert_eq!(shown(("f", Some("git")), off), listed(&[]), "off");
    }

    #[test]
    fn an_owner_names_itself_by_its_registered_name_else_its_id() {
        let decor = Decor {
            names: BTreeMap::from([("git".to_owned(), "Git".to_owned())]),
            ..with_actions(BTreeSet::new())
        };
        assert_eq!(decor.owner_name("git"), "Git");
        assert_eq!(decor.owner_name("flow"), "flow");
    }
}
