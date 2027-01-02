use slotview::{Action, Hover, Placement};

use crate::session::Row;
use crate::view::menu::extension_items;
use crate::view::menu::menu_context::MenuContext;
use crate::view::menu::menu_entry::MenuEntry;
use crate::view::menu::row_menu::core::{NEW_THREAD, REMOVE, core_entries, verb_entry};
use crate::view::menu::row_verb::RowVerb;

const RETRY: &str = "Retry";
const DISMISS: &str = "Dismiss";

pub fn whole_row_menu(
    row: &Row,
    context: &MenuContext,
) -> Vec<MenuEntry> {
    if row.cancellable_operation().is_some() {
        return core_entries(row, context);
    }
    let mut core = core_entries(row, context);
    let in_menu = |action: &&Action| action.placement == Placement::Menu;
    let mut actions: Vec<Action> = row.actions.iter().filter(in_menu).cloned().collect();
    for item in RowVerb::offered(row) {
        match item {
            Hover::Action(action) => actions.extend(missing_action(*action, &actions)),
            Hover::Core(verb) => core.extend(missing_entry(row, verb, &core)),
        }
    }
    extension_items::compose(core, (&row.id, &actions))
}

fn missing_action(
    action: Action,
    listed: &[Action],
) -> Option<Action> {
    let is_listed = listed.iter().any(|known| known.opens_the_same_as(&action));
    (!is_listed).then(|| action.in_menu())
}

fn missing_entry(
    row: &Row,
    verb: RowVerb,
    listed: &[MenuEntry],
) -> Option<MenuEntry> {
    let label = match verb {
        RowVerb::Thread => NEW_THREAD,
        RowVerb::Retry => RETRY,
        RowVerb::Dismiss => DISMISS,
        RowVerb::Remove => REMOVE,
        RowVerb::RepoMenu => return None,
    };
    verb_entry(row, verb, label).filter(|entry| !listed.contains(entry))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::{Operation, OperationPhase, RowKind};

    const DECLARED: &str = r#"[
        {"id":"git.import","placement":"hover","on":"always","label":"Import","order":"before:Rename"},
        {"id":"git.discard","placement":"hover","on":"always","label":"Discard…","icon":"x","hold":true},
        {"id":"git.lock","placement":"menu","on":"always","label":"Lock"}
    ]"#;

    fn user_chat() -> Row {
        let mut row = Row::new("w", RowKind::Chat, 1, "feat");
        row.actions = Action::read_all(DECLARED).unwrap_or_default();
        row
    }

    fn worktree() -> Row {
        let mut row = user_chat();
        row.owner = Some("git".into());
        row.path = Some("/w".into());
        row
    }

    fn repository() -> Row {
        let mut row = worktree();
        (row.kind, row.owned_root) = (RowKind::Folder, true);
        row
    }

    fn importing() -> Row {
        let opens = r#""opens":{"newThread":{"mode":"import"}}"#;
        let declared = format!(
            r#"[{{"id":"git.import","placement":"hover","on":"always","label":"Import",{opens}}},
                {{"id":"git.branches","placement":"menu","on":"always","label":"Import branches",{opens}}},
                {{"id":"git.remove","placement":"menu","on":"always","label":"Delete Repo","hold":true}}]"#
        );
        let mut row = repository();
        row.actions = Action::read_all(&declared).unwrap_or_default();
        row
    }

    fn greyed() -> Row {
        let mut row = worktree();
        row.greyed = true;
        row
    }

    fn working(
        id: Option<&str>,
        phase: OperationPhase,
    ) -> Row {
        let mut row = worktree();
        row.operation = Some(Operation {
            label: "feat".into(),
            phase,
            id: id.map(Into::into),
            detail: None,
            dismissible: true,
        });
        row
    }

    fn refused() -> OperationPhase {
        OperationPhase::Failed {
            reason: "no".into(),
        }
    }

    fn undiscardable() -> Row {
        let mut row = working(None, refused());
        row.actions.retain(|action| action.id != "git.discard");
        row
    }

    fn discardable() -> Row {
        let mut row = working(None, refused());
        row.owner = None;
        row
    }

    type Case = (&'static str, fn() -> Row, &'static [&'static str]);

    const CASES: &[Case] = &[
        (
            "a thread's verbs are in its menu already",
            user_chat,
            &[
                "Rename",
                "New folder",
                "New thread",
                "Remove",
                "Lock",
                "Import",
                "Discard…",
            ],
        ),
        (
            "what hovers follows the extension's menu in its order",
            worktree,
            &[
                "Rename",
                "New folder",
                "New thread",
                "Lock",
                "Import",
                "Discard…",
            ],
        ),
        (
            "a repository",
            repository,
            &[
                "Rename",
                "New folder",
                "New thread",
                "Lock",
                "Import",
                "Discard…",
            ],
        ),
        (
            "what the menu opens already does not come again from what hovers",
            importing,
            &[
                "Rename",
                "New folder",
                "New thread",
                "Import branches",
                "Delete Repo",
            ],
        ),
        (
            "nothing hovers over a greyed row",
            greyed,
            &["Rename", "New folder", "Lock"],
        ),
        (
            "a row whose work can be stopped only stops",
            || working(Some("op"), OperationPhase::Running),
            &["Cancel"],
        ),
        (
            "nothing hovers over a row that is being worked on",
            || working(None, OperationPhase::Running),
            &["Rename", "New folder", "New thread", "Lock"],
        ),
        (
            "a failed row: its owner's buttons and Crowbar's x",
            undiscardable,
            &["Rename", "New folder", "Dismiss", "Lock", "Import"],
        ),
        (
            "a failed operation is run again or dismissed",
            || working(Some("op"), refused()),
            &["Rename", "New folder", "Retry", "Dismiss", "Lock"],
        ),
        (
            "a failed thread its owner discards",
            discardable,
            &["Remove", "Lock", "Import", "Discard…"],
        ),
    ];

    fn label(entry: &MenuEntry) -> Option<&str> {
        match entry {
            MenuEntry::Action { label, .. } | MenuEntry::Unavailable { label, .. } => Some(label),
            _ => None,
        }
    }

    #[test]
    fn the_whole_menu_has_what_hovers_over_the_row_once() {
        for (name, build, expected) in CASES {
            let entries = whole_row_menu(&build(), &MenuContext::default());
            let labels: Vec<&str> = entries.iter().filter_map(label).collect();
            assert_eq!(labels, *expected, "{name}");
        }
    }

    #[test]
    fn what_hovers_is_as_unavailable_and_as_dangerous_in_the_menu() {
        let mut row = worktree();
        row.actions
            .iter_mut()
            .for_each(|action| action.enabled = false);
        let entries = whole_row_menu(&row, &MenuContext::default());
        let discard = entries.last().expect("discard is the last");
        let MenuEntry::Unavailable { tooltip, .. } = discard else {
            panic!("it is unavailable");
        };
        assert_eq!(tooltip.as_deref(), Some("Discard…"));
        assert!(discard.is_destructive());
    }
}
