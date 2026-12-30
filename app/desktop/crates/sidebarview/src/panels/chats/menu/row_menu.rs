use sidebar::{
    Anchoring, Command, Intent, MenuContext, MoveTarget, OperationId, Question, Row, RowKind,
};

use crate::chrome::MenuEntry;
use crate::panels::chats::menu::extension_items;
use crate::panels::chats::row_elements::{RowVerb, owner_discards_failure};

const RENAME: &str = "Rename";
const NEW_THREAD: &str = "New thread";
const REMOVE: &str = "Remove";

pub(crate) fn row_menu(
    row: &Row,
    context: &MenuContext,
) -> Vec<MenuEntry> {
    if let Some(operation) = row.cancellable_operation() {
        return vec![cancel_entry(operation)];
    }
    if row.kind == RowKind::Chat && owner_discards_failure(row) {
        let remove = verb_entry(row, RowVerb::Remove, REMOVE);
        return extension_items::compose(remove.into_iter().collect(), row);
    }
    let core = rename_entry(row)
        .into_iter()
        .chain(folder_entry(row))
        .chain(RowVerb::thread_of(row).and_then(|verb| verb_entry(row, verb, NEW_THREAD)))
        .chain(move_entries(row, context))
        .chain(RowVerb::removal_of(row).and_then(|verb| verb_entry(row, verb, REMOVE)))
        .collect();
    extension_items::compose(core, row)
}

fn cancel_entry(operation: OperationId) -> MenuEntry {
    let command = Command::CancelOperation(operation);
    MenuEntry::action("Cancel", Intent::Send(command))
}

fn verb_entry(
    row: &Row,
    verb: RowVerb,
    label: &str,
) -> Option<MenuEntry> {
    let intent = verb.intent(row)?;
    Some(MenuEntry::action(label, intent))
}

fn rename_entry(row: &Row) -> Option<MenuEntry> {
    if has_lead_badge(row) || row.anchoring == Anchoring::Anchored {
        return None;
    }
    if row.is_folder_of_off_extension() {
        return Some(unavailable_rename());
    }
    Some(MenuEntry::action(
        RENAME,
        Intent::StartRename(row.id.clone()),
    ))
}

fn unavailable_rename() -> MenuEntry {
    MenuEntry::unavailable(RENAME)
}

fn has_lead_badge(row: &Row) -> bool {
    row.badges.iter().any(|badge| badge.lead)
}

fn folder_entry(row: &Row) -> Option<MenuEntry> {
    let folder = Command::CreateFolder(Some(row.id.clone()));
    let entry = MenuEntry::action("New folder", Intent::Send(folder));
    row.owner_off.is_none().then_some(entry)
}

fn move_entries(
    row: &Row,
    context: &MenuContext,
) -> Vec<MenuEntry> {
    let submenu = (!context.targets.is_empty()).then(|| move_submenu(row, context));
    let cancel = row.pending_move.is_some().then(|| {
        let intent = Intent::Send(Command::CancelMove(row.id.clone()));
        MenuEntry::action("Cancel move", intent)
    });
    submenu
        .into_iter()
        .chain(cancel)
        .chain(kill_entries(context, &row.id).into_iter().flatten())
        .collect()
}

fn move_targets(
    row: &Row,
    context: &MenuContext,
) -> Vec<MenuEntry> {
    let entry = |target: &MoveTarget| move_entry(row, target);
    context.targets.iter().map(entry).collect()
}

fn move_entry(
    row: &Row,
    target: &MoveTarget,
) -> MenuEntry {
    let command = Command::MoveTo {
        row: row.id.clone(),
        target: target.id.clone(),
    };
    MenuEntry::action(&target.label, Intent::Send(command))
}

fn move_submenu(
    row: &Row,
    context: &MenuContext,
) -> MenuEntry {
    MenuEntry::Submenu {
        label: "Move to…".into(),
        entries: move_targets(row, context),
    }
}

fn kill_entries(
    context: &MenuContext,
    row: &sidebar::RowId,
) -> Option<[MenuEntry; 2]> {
    let title = context.running.as_deref()?;
    let question = Question::kill(row.clone(), title);
    let kill = MenuEntry::action("Kill agent", Intent::Ask(question));
    Some([MenuEntry::Separator, kill])
}

#[cfg(test)]
mod tests {
    use super::*;
    use gpui::TestAppContext;
    use sidebar::{DemoShell, RowId};
    use slotview::{Action, ActionState};
    use slotview::{Badge, Tone};
    use ui::AlertRequest;

    use crate::test_support::answer_alerts_with;
    use crate::test_support::prelude::open;

    fn labels(entries: &[MenuEntry]) -> Vec<String> {
        entries
            .iter()
            .map(|entry| match entry {
                MenuEntry::Action { label, .. }
                | MenuEntry::Submenu { label, .. }
                | MenuEntry::Unavailable { label, .. } => label.clone(),
                MenuEntry::Separator => "---".into(),
            })
            .collect()
    }

    fn lead_badged_chat() -> (Row, MenuContext) {
        let mut row = Row::new("c", RowKind::Chat, 2, "hi");
        row.badges = vec![Badge {
            icon: None,
            text: Some("G".into()),
            tone: Tone::Neutral,
            tooltip: None,
            lead: true,
            compact: false,
        }];
        (row, MenuContext::default())
    }

    fn chat() -> (Row, MenuContext) {
        let row = Row::new("c", RowKind::Chat, 2, "hi");
        let target = MoveTarget {
            id: RowId::from("f"),
            label: "src".into(),
            kind: RowKind::Folder,
        };
        let context = MenuContext {
            targets: vec![target],
            ..MenuContext::default()
        };
        (row, context)
    }

    fn moving_chat() -> (Row, MenuContext) {
        let mut row = Row::new("c", RowKind::Chat, 2, "hi");
        row.pending_move = Some("src".into());
        (row, MenuContext::default())
    }

    fn running_chat() -> (Row, MenuContext) {
        let row = Row::new("c", RowKind::Chat, 2, "hi");
        let context = MenuContext {
            running: Some("hi".into()),
            ..MenuContext::default()
        };
        (row, context)
    }

    fn running_moving_chat() -> (Row, MenuContext) {
        let mut row = Row::new("c", RowKind::Chat, 2, "hi");
        row.pending_move = Some("src".into());
        let context = MenuContext {
            running: Some("hi".into()),
            ..MenuContext::default()
        };
        (row, context)
    }

    type Case = (
        &'static str,
        fn() -> (Row, MenuContext),
        &'static [&'static str],
    );

    fn lead_badged() -> (Row, MenuContext) {
        let mut row = Row::new("r", RowKind::Folder, 0, "demo");
        row.badges = vec![Badge {
            icon: Some("lock".into()),
            text: None,
            tone: Tone::Muted,
            tooltip: None,
            lead: true,
            compact: false,
        }];
        (row, MenuContext::default())
    }

    fn anchored() -> (Row, MenuContext) {
        let mut row = Row::new("c", RowKind::Chat, 2, "hi");
        row.anchoring = Anchoring::Anchored;
        (row, MenuContext::default())
    }

    fn owner_off() -> (Row, MenuContext) {
        let mut row = Row::new("f", RowKind::Folder, 0, "Release");
        row.owner = Some("flows".into());
        row.owner_off = Some("Git".into());
        (row, MenuContext::default())
    }

    fn off_worktree() -> (Row, MenuContext) {
        let mut row = Row::new("w", RowKind::Chat, 1, "feat");
        row.owner = Some("git".into());
        row.owner_off = Some("Git".into());
        (row, MenuContext::default())
    }

    fn user_folder_of_off() -> (Row, MenuContext) {
        let mut row = Row::new("u", RowKind::Folder, 1, "notes");
        row.owner_off = Some("Git".into());
        (row, MenuContext::default())
    }

    fn busy_folder() -> (Row, MenuContext) {
        let (mut row, context) = owned_folder();
        row.operation = Some(sidebar::Operation {
            label: "Release".into(),
            phase: sidebar::OperationPhase::Running,
            id: Some(OperationId::from("op")),
            detail: None,
            dismissible: true,
        });
        (row, context)
    }

    fn owned_folder() -> (Row, MenuContext) {
        let mut row = Row::new("f", RowKind::Folder, 0, "Release");
        row.owner = Some("flows".into());
        (row, MenuContext::default())
    }

    const DECLARED: &str = r#"[
        {"id":"git.lock","placement":"menu","on":"always","label":"Lock"},
        {"id":"git.sync","placement":"menu","on":"always","label":"Sync","parent":"git.more"},
        {"id":"git.more","placement":"menu","on":"always","label":"More"},
        {"id":"git.hover","placement":"hover","on":"always","label":"Hover"}
    ]"#;

    fn extended(locked_out: Option<&str>) -> (Row, MenuContext) {
        let (mut row, context) = running_chat();
        row.actions = Action::read_all(DECLARED)
            .unwrap_or_default()
            .into_iter()
            .map(|mut action| {
                action.enabled = locked_out != Some(action.id.as_str());
                action.of_extension("git", "Git")
            })
            .collect();
        (row, context)
    }

    fn extension_items() -> (Row, MenuContext) {
        extended(None)
    }

    fn lock_entry_of((row, context): &(Row, MenuContext)) -> Option<MenuEntry> {
        row_menu(row, context)
            .into_iter()
            .find(|entry| labels(std::slice::from_ref(entry)) == ["Lock"])
    }

    fn failed_thread() -> (Row, MenuContext) {
        let mut row = Row::new("c", RowKind::Chat, 1, "New thread");
        let phase = sidebar::OperationPhase::Failed {
            reason: "no".into(),
        };
        row.operation = Some(sidebar::Operation {
            label: "feature".into(),
            phase,
            id: None,
            detail: None,
            dismissible: true,
        });
        let discard = r#"[{"id":"git.discard","placement":"hover","on":"always","label":"Discard","icon":"x"}]"#;
        let declared = Action::read_all(discard).unwrap_or_default().into_iter();
        row.actions = declared.map(|it| it.of_extension("git", "Git")).collect();
        (row, MenuContext::default())
    }

    const CASES: &[Case] = &[
        (
            "a failed thread its owner discards can still be removed",
            failed_thread,
            &["Remove"],
        ),
        ("a busy folder offers only cancel", busy_folder, &["Cancel"]),
        (
            "extension items follow core after a separator",
            extension_items,
            &[
                "Rename",
                "New folder",
                "New thread",
                "---",
                "Kill agent",
                "Remove",
                "---",
                "Lock",
                "More",
            ],
        ),
        (
            "a row with a lead badge offers no rename",
            lead_badged_chat,
            &["New folder", "New thread", "Remove"],
        ),
        (
            "chats offer move in order",
            chat,
            &["Rename", "New folder", "New thread", "Move to…", "Remove"],
        ),
        (
            "a running agent can be killed",
            running_chat,
            &[
                "Rename",
                "New folder",
                "New thread",
                "---",
                "Kill agent",
                "Remove",
            ],
        ),
        (
            "cancel move comes before the kill, which sits apart",
            running_moving_chat,
            &[
                "Rename",
                "New folder",
                "New thread",
                "Cancel move",
                "---",
                "Kill agent",
                "Remove",
            ],
        ),
        (
            "a pending move offers cancel",
            moving_chat,
            &[
                "Rename",
                "New folder",
                "New thread",
                "Cancel move",
                "Remove",
            ],
        ),
        (
            "a lead badge removes rename",
            lead_badged,
            &["New folder", "New thread", "Remove"],
        ),
        (
            "an anchored row offers no rename",
            anchored,
            &["New folder", "New thread", "Remove"],
        ),
        (
            "an off extension's folder offers no new folder",
            owner_off,
            &["Rename", "New thread"],
        ),
        (
            "a thread row of an off extension offers no new folder",
            off_worktree,
            &["Rename", "New thread"],
        ),
        (
            "a user folder inside an off one offers no new folder",
            user_folder_of_off,
            &["Rename", "New thread", "Remove"],
        ),
        (
            "core never offers delete on an owned folder",
            owned_folder,
            &["Rename", "New folder", "New thread"],
        ),
    ];

    #[test]
    fn each_row_kind_gets_its_menu_in_order() {
        for (name, build, expected) in CASES {
            let (row, context) = build();
            assert_eq!(labels(&row_menu(&row, &context)), *expected, "{name}");
        }
    }

    #[test]
    fn rename_is_unavailable_only_while_the_owner_is_off() {
        let (off, context) = owner_off();
        let (on, _) = owned_folder();
        let (thread, _) = off_worktree();
        let (own, _) = user_folder_of_off();
        let first = |row: &Row| row_menu(row, &context).remove(0);
        assert!(matches!(first(&off), MenuEntry::Unavailable { .. }));
        for row in [on, thread, own] {
            assert!(
                matches!(first(&row), MenuEntry::Action { .. }),
                "{}",
                row.label
            );
        }
    }

    type ItemCase = (&'static str, &'static str, &'static str, usize);

    const ITEM_CASES: &[ItemCase] = &[
        (
            "git.lock",
            "Lock",
            r#"{"id":"git.lock","placement":"menu","on":"stated","label":"Lock"}"#,
            0,
        ),
        (
            "git.import-branches",
            "Import branches",
            concat!(
                r#"{"id":"git.import-branches","placement":"menu","on":"stated","#,
                r#""label":"Import branches","opens":{"newThread":{"mode":"import"}}}"#,
            ),
            0,
        ),
        (
            "git.remove",
            "Delete Repo",
            concat!(
                r#"{"id":"git.remove","placement":"menu","on":"stated","label":"Delete Repo","#,
                r#""hold":true,"opens":{"modal":"remove-repo","onClose":"git.remove-done"}}"#,
            ),
            0,
        ),
        (
            "git.prune",
            "Prune",
            concat!(
                r#"{"id":"git.prune","placement":"menu","on":"stated","label":"Prune","#,
                r#""confirm":{"title":"Prune?","confirmLabel":"Prune","destructive":true}}"#,
            ),
            1,
        ),
    ];

    fn pushed(
        id: &str,
        declared: &str,
    ) -> (Row, MenuContext) {
        let declared = Action::read_all(&format!("[{declared}]")).unwrap_or_default();
        let states = ActionState::read_all(&format!(r#"[{{"id":"{id}"}}]"#)).unwrap_or_default();
        let mut row = Row::new("r", RowKind::Folder, 0, "demo");
        let resolved = Action::resolve_all(&declared, &states, None).into_iter();
        row.actions = resolved
            .map(|action| action.of_extension("git", "Git"))
            .collect();
        (row, MenuContext::default())
    }

    fn chosen(
        (row, context): &(Row, MenuContext),
        label: &str,
    ) -> Intent {
        let listed = row_menu(row, context)
            .into_iter()
            .find_map(|entry| match entry {
                MenuEntry::Action {
                    label: found,
                    intent,
                    ..
                } => (found == label).then_some(intent),
                _ => None,
            });
        let Some(intent) = listed else {
            panic!("{label} is listed");
        };
        intent
    }

    fn run_of(action: &str) -> Command {
        Command::RunRowAction {
            row: RowId::from("r"),
            extension: "git".into(),
            action: action.to_owned(),
        }
    }

    #[gpui::test]
    fn a_chosen_extension_item_runs_on_its_row_like_a_hover_button(cx: &mut TestAppContext) {
        let asked = answer_alerts_with(cx, Some(AlertRequest::GO));
        let (recorder, sidebar, cx) = open(cx, DemoShell::reference());
        for (action, label, declared, confirms) in ITEM_CASES {
            let intent = chosen(&pushed(action, declared), label);
            let (asked_before, sent_before) = (asked.borrow().len(), recorder.sent().len());
            sidebar.update_in(cx, |this, window, cx| this.apply(intent, window, cx));
            cx.run_until_parked();
            let wanted = run_of(action);
            assert_eq!(&recorder.sent()[sent_before..], [wanted], "{action}");
            assert_eq!(asked.borrow().len() - asked_before, *confirms, "{action}");
        }
    }

    #[test]
    fn cancel_stops_the_operation_the_folder_is_busy_with() {
        let cancel = Command::CancelOperation(OperationId::from("op"));
        assert_eq!(chosen(&busy_folder(), "Cancel"), Intent::Send(cancel));
    }

    #[test]
    fn a_disabled_extension_item_cannot_run() {
        let disabled = lock_entry_of(&extended(Some("git.lock")));
        assert!(matches!(disabled, Some(MenuEntry::Unavailable { .. })));
    }

    #[test]
    fn move_to_lists_the_destinations() {
        let (row, context) = chat();
        let entries = row_menu(&row, &context);
        let MenuEntry::Submenu {
            entries: targets, ..
        } = &entries[3]
        else {
            panic!("move to is a submenu");
        };
        assert_eq!(labels(targets), ["src"], "destinations");
    }
}
