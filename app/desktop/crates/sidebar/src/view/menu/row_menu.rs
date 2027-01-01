mod core;
mod whole;

use crate::session::Row;
use crate::view::menu::extension_items;
use crate::view::menu::menu_context::MenuContext;
use crate::view::menu::menu_entry::MenuEntry;
use crate::view::menu::row_menu::core::core_entries;

pub use whole::whole_row_menu;

pub fn row_menu(
    row: &Row,
    context: &MenuContext,
) -> Vec<MenuEntry> {
    let core = core_entries(row, context);
    if row.cancellable_operation().is_some() {
        return core;
    }
    extension_items::compose(core, (&row.id, &row.actions))
}

#[cfg(test)]
mod tests {
    use slotview::{Action, Badge, Tone};

    use super::*;
    use crate::session::{
        Command, Intent, MoveTarget, Operation, OperationId, OperationPhase, RowId, RowKind,
    };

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
        row.operation = Some(Operation {
            label: "Release".into(),
            phase: OperationPhase::Running,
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
        let phase = OperationPhase::Failed {
            reason: "no".into(),
        };
        row.operation = Some(Operation {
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
            "an off extension's folder offers no new folder",
            owner_off,
            &["Rename"],
        ),
        (
            "a thread row of an off extension offers no new folder",
            off_worktree,
            &["Rename"],
        ),
        (
            "a user folder inside an off one offers no new folder",
            user_folder_of_off,
            &["Rename", "New thread", "Remove"],
        ),
        (
            "core never offers delete on an owned folder",
            owned_folder,
            &["Rename", "New folder"],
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
}
