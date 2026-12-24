use std::collections::{BTreeMap, BTreeSet};

use serde_json::Value;
use slotview::{Action, ActionState};

use crate::model::live::FolderRecord;
use crate::model::live::FolderStateKind;
use crate::model::live::HostSlot;
use crate::model::live::IconCache;
use crate::slots::{Decoration, DecorationKind, OwnerOrder, SlotStore, Target, TargetKind};

const ACTIONS_SURFACE: &str = "row.actions";

const SPACE_ACTIONS_SURFACE: &str = "space.actions";

pub(crate) struct Decor<'a> {
    pub(crate) icons: &'a IconCache,
    space: &'a str,
    slots: &'a SlotStore,
    off: BTreeSet<String>,
    order: OwnerOrder,
    names: BTreeMap<String, String>,
    declared: Vec<Action>,
    retries: Vec<Action>,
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
        let entries = slot.extensions.entries();
        Self {
            names,
            order: OwnerOrder::of(entries.iter().map(|entry| entry.id.as_str())),
            declared: crate::extensions::declared_row_actions(&entries),
            retries: crate::extensions::declared_retry_actions(&entries),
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
            order: OwnerOrder::default(),
            names: BTreeMap::new(),
            declared: Vec::new(),
            retries: Vec::new(),
        }
    }

    pub(crate) fn is_off(
        &self,
        owner: &str,
    ) -> bool {
        self.off.contains(owner)
    }

    pub(crate) fn space(&self) -> &'a str {
        self.space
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
        let states = self.pushed(targets, ACTIONS_SURFACE);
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

    pub(crate) fn offer_retry(
        &self,
        actions: &mut Vec<Action>,
        (folder, targets): (&FolderRecord, &[Target]),
    ) {
        let failed = folder.state.kind == FolderStateKind::Failed;
        let daemon_failed = failed && !folder.state.operation.is_empty();
        let owner_speaks = self.is_off(&folder.owner) || self.has_pushed(targets, &folder.owner);
        if !daemon_failed || owner_speaks {
            return;
        }
        let missing = |retry: &&Action| {
            let same =
                |action: &Action| action.extension == retry.extension && action.id == retry.id;
            retry.extension == folder.owner && !actions.iter().any(same)
        };
        let offered: Vec<Action> = self.retries.iter().filter(missing).cloned().collect();
        actions.extend(offered);
    }

    pub(crate) fn withhold_retry(
        &self,
        actions: &mut Vec<Action>,
    ) {
        actions.retain(|action| {
            let retries =
                |retry: &Action| retry.extension == action.extension && retry.id == action.id;
            !self.retries.iter().any(retries)
        });
    }

    pub(crate) fn space_states(&self) -> Vec<(String, ActionState)> {
        let space = Target::new(TargetKind::Space, self.space);
        self.pushed(&[space], SPACE_ACTIONS_SURFACE)
    }

    fn has_pushed(
        &self,
        targets: &[Target],
        owner: &str,
    ) -> bool {
        self.pushed(targets, ACTIONS_SURFACE)
            .iter()
            .any(|(extension, _)| extension == owner)
    }

    fn pushed(
        &self,
        targets: &[Target],
        surface: &str,
    ) -> Vec<(String, ActionState)> {
        targets
            .iter()
            .flat_map(|target| self.items(target, surface))
            .filter(|decoration| decoration.kind == DecorationKind::Actions)
            .flat_map(|decoration| {
                let owner = decoration.owner;
                states_of(&decoration.data)
                    .into_iter()
                    .map(move |state| (owner.clone(), state))
            })
            .collect()
    }

    pub(crate) fn items(
        &self,
        target: &Target,
        surface: &str,
    ) -> Vec<Decoration> {
        let held = self.slots.items(self.space, target, surface);
        self.order.arranged(held)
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

    const PUSHED: &str = r#"{"revision":1,"entries":[{"owner":"git","targetKind":"folder","targetId":"f","surface":"row.actions","items":[{"kind":"actions","data":[{"id":"git.discard","enabled":false}]}]}]}"#;

    fn with_actions(off: BTreeSet<String>) -> Decor<'static> {
        let slots = Box::leak(Box::new(SlotStore::default()));
        let icons = Box::leak(Box::new(IconCache::default()));
        slots.open_space("p");
        slots.load(
            "p",
            serde_json::from_str(PUSHED).unwrap_or_else(|error| panic!("{error}")),
        );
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
        off: &[&str],
    ) -> Vec<String> {
        let targets = [Target::new(TargetKind::Folder, target)];
        let off = off
            .iter()
            .map(|extension| (*extension).to_owned())
            .collect();
        with_actions(off)
            .actions(&targets, owner)
            .into_iter()
            .map(|action| format!("{}={}", action.id, action.enabled))
            .collect()
    }

    const BADGED: &str = r#"{"revision":1,"entries":[{"owner":"aa","targetKind":"folder","targetId":"f","surface":"row.badges","items":[{"kind":"badge"}]},{"owner":"git","targetKind":"folder","targetId":"f","surface":"row.badges","items":[{"kind":"badge"}]},{"owner":"zz","targetKind":"folder","targetId":"f","surface":"row.badges","items":[{"kind":"badge"}]}]}"#;

    #[test]
    fn a_rows_decorations_come_in_the_extensions_install_order() {
        let (slots, icons) = (SlotStore::default(), IconCache::default());
        slots.open_space("p");
        slots.load("p", serde_json::from_str(BADGED).unwrap());
        let decor = Decor {
            order: OwnerOrder::of(["git", "zz", "aa"]),
            ..Decor::new(("p", &slots, &icons), BTreeSet::new())
        };
        let target = Target::new(TargetKind::Folder, "f");
        let owners: Vec<String> = decor
            .items(&target, "row.badges")
            .into_iter()
            .map(|decoration| decoration.owner)
            .collect();
        assert_eq!(owners, ["git", "zz", "aa"]);
    }

    #[test]
    fn actions_are_the_declared_items_shown_by_owner_and_pushed_state() {
        let cases = [
            (
                ("f", Some("git")),
                vec![],
                vec!["git.discard=false", "git.import=true"],
            ),
            (("f", None), vec![], vec!["git.discard=false"]),
            (("g", Some("git")), vec![], vec!["git.import=true"]),
            (("f", Some("git")), vec!["git"], vec![]),
        ];
        for (at, off, expected) in cases {
            assert_eq!(shown(at, &off), expected, "{at:?} off {off:?}");
        }
    }

    type Offered = (
        &'static str,
        &'static str,
        Option<&'static str>,
        &'static [&'static str],
    );

    const DAEMON_FAILED: &str = r#"{"kind":"failed","operation":"op"}"#;

    const RETRIES: [Offered; 5] = [
        ("enabled:running", DAEMON_FAILED, None, &["git.retry"]),
        ("enabled:running", r#"{"kind":"failed"}"#, None, &[]),
        (
            "enabled:running",
            r#"{"kind":"busy","operation":"op"}"#,
            None,
            &[],
        ),
        ("enabled:running", DAEMON_FAILED, Some("git.plain"), &[]),
        ("disabled:off", DAEMON_FAILED, None, &[]),
    ];

    async fn offered(
        status: &str,
        state_of_folder: &str,
        pushed: Option<&str>,
    ) -> Vec<String> {
        let (mut state, _) = crate::test_support::rigs::modal_rig::rig(status, None)
            .await
            .unwrap();
        let store = &mut state.hosts[0].store;
        let mut folder = store.folders.get("r").unwrap().clone();
        folder.state = serde_json::from_str(state_of_folder).unwrap();
        store.folders.put("r", 2, folder);
        if let Some(action) = pushed {
            push(&state.hosts[0].slots, action);
        }
        let rows = crate::model::sidebar::reads::tree(&state, &"p".into()).rows;
        let row = rows.iter().find(|row| row.id.as_str() == "rdo").unwrap();
        let actions = row.actions.iter().map(|action| action.id.clone());
        actions.filter(|id| id == "git.retry").collect()
    }

    fn push(
        slots: &SlotStore,
        action: &str,
    ) {
        let snapshot = format!(
            r#"{{"revision":1,"entries":[{{"owner":"git","targetKind":"folder","targetId":"r","surface":"row.actions","items":[{{"kind":"actions","data":[{{"id":"{action}"}}]}}]}}]}}"#
        );
        slots.open_space("p");
        slots.load("p", serde_json::from_str(&snapshot).unwrap());
    }

    async fn assert_offered(cases: &[Offered]) {
        for &(status, folder, pushed, wanted) in cases {
            let shown = offered(status, folder, pushed).await;
            assert_eq!(shown, wanted, "{status} {folder} {pushed:?}");
        }
    }

    #[tokio::test]
    async fn a_folder_the_daemon_failed_offers_the_owners_retry() {
        assert_offered(&RETRIES).await;
    }

    #[tokio::test]
    async fn a_failed_folder_whose_thread_is_gone_offers_no_retry() {
        let (mut state, _) = crate::test_support::rigs::modal_rig::rig("enabled:running", None)
            .await
            .unwrap();
        let store = &mut state.hosts[0].store;
        let mut folder = store.folders.get("r").unwrap().clone();
        folder.state = serde_json::from_str(DAEMON_FAILED).unwrap();
        folder.for_thread = "gone".into();
        store.folders.put("r", 2, folder);
        let left_behind = serde_json::json!({"id": "op", "kind": "thread.create",
            "state": "failed", "spaceId": "p", "folderId": "r", "threadId": "gone"});
        store
            .operations
            .put("op", 1, serde_json::from_value(left_behind).unwrap());
        push(&state.hosts[0].slots, "git.retry");
        let rows = crate::model::sidebar::reads::tree(&state, &"p".into()).rows;
        assert!(
            rows.iter().all(|row| row.id.as_str() != "gone"),
            "no thread row"
        );
        let row = rows.iter().find(|row| row.id.as_str() == "r").unwrap();
        let shown: Vec<&str> = row
            .actions
            .iter()
            .map(|action| action.id.as_str())
            .collect();
        assert!(!shown.contains(&"git.retry"), "{shown:?}");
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
