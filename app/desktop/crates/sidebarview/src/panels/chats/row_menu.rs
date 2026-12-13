use sidebar::{Command, Intent, Lock, MenuContext, MoveTarget, Question, Row, RowKind};

use crate::overlays::MenuEntry;

const RENAME: &str = "Rename";

mod extension_items;
mod git_items;

use git_items::{git_entries, with_git};

pub(crate) fn row_menu(
    row: &Row,
    context: &MenuContext,
) -> Vec<MenuEntry> {
    let core = rename_entry(row)
        .into_iter()
        .chain(std::iter::once(folder_entry(row)))
        .chain(move_entries(row, context))
        .collect();
    let shown = with_git(core, git_entries(row));
    extension_items::compose(shown, row, context)
}

fn rename_entry(row: &Row) -> Option<MenuEntry> {
    if is_locked_branch(row) || has_lead_badge(row) {
        return None;
    }
    if row.owner_off.is_some() {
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

fn is_locked_branch(row: &Row) -> bool {
    row.kind == RowKind::Branch && row.lock == Lock::Locked
}

fn folder_entry(row: &Row) -> MenuEntry {
    let folder = Command::CreateFolder(Some(row.id.clone()));
    MenuEntry::action("New folder", Intent::Send(folder))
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
    use sidebar::{OwnerValues, ProjectId, RowId, Workspace, WorkspaceStatus};
    use slotview::Action;
    use slotview::{Badge, Tone};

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

    fn workspace(status: WorkspaceStatus) -> Workspace {
        Workspace {
            status,
            branch: "b".into(),
            added: 0,
            deleted: 0,
            held_by_path: None,
        }
    }

    fn repo() -> (Row, MenuContext) {
        let row = Row::new("r", RowKind::RepoHeader, 0, "demo");
        (row, MenuContext::default())
    }

    fn locked_branch() -> (Row, MenuContext) {
        let mut row = Row::new("b", RowKind::Branch, 1, "main");
        row.lock = Lock::Locked;
        (row, MenuContext::default())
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

    fn placeholder() -> (Row, MenuContext) {
        let mut row = Row::new("b", RowKind::Branch, 1, "wip");
        row.workspace = Some(workspace(WorkspaceStatus::Placeholder));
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
        let mut row = Row::new("r", RowKind::RepoHeader, 0, "demo");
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

    fn owned_folder() -> (Row, MenuContext) {
        let mut row = Row::new("f", RowKind::Folder, 0, "Release");
        row.owner = Some("flows".into());
        (row, MenuContext::default())
    }

    fn owned_repo() -> (Row, MenuContext) {
        let mut row = Row::new("r", RowKind::RepoHeader, 0, "demo");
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
        let (mut row, mut context) = running_chat();
        context.space = Some(ProjectId::from("p"));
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

    const CASES: &[Case] = &[
        (
            "extension items follow core after a separator",
            extension_items,
            &[
                "Rename",
                "New folder",
                "---",
                "Kill agent",
                "---",
                "Lock",
                "More",
            ],
        ),
        (
            "a repo header keeps git's items after a separator",
            repo,
            &[
                "Rename",
                "New folder",
                "---",
                "Import branches",
                "Delete Repo",
            ],
        ),
        (
            "a locked branch cannot be renamed but can be unlocked",
            locked_branch,
            &["New folder", "---", "Unlock"],
        ),
        (
            "a row with a lead badge offers no rename",
            lead_badged_chat,
            &["New folder"],
        ),
        (
            "placeholders cannot be locked",
            placeholder,
            &["Rename", "New folder"],
        ),
        (
            "chats offer move in order",
            chat,
            &["Rename", "New folder", "Move to…"],
        ),
        (
            "a running agent can be killed",
            running_chat,
            &["Rename", "New folder", "---", "Kill agent"],
        ),
        (
            "cancel move comes before the kill, which sits apart",
            running_moving_chat,
            &["Rename", "New folder", "Cancel move", "---", "Kill agent"],
        ),
        (
            "a pending move offers cancel",
            moving_chat,
            &["Rename", "New folder", "Cancel move"],
        ),
        (
            "a lead badge removes rename",
            lead_badged,
            &["New folder", "---", "Import branches", "Delete Repo"],
        ),
        (
            "rename is disabled while the owner is off",
            owner_off,
            &["Rename", "New folder"],
        ),
        (
            "core never offers delete on an owned folder",
            owned_folder,
            &["Rename", "New folder"],
        ),
        (
            "core never offers delete on an owned repo header",
            owned_repo,
            &["Rename", "New folder", "---", "Import branches"],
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
        let first = |row: &Row| row_menu(row, &context).remove(0);
        assert!(matches!(first(&off), MenuEntry::Unavailable { .. }));
        assert!(matches!(first(&on), MenuEntry::Action { .. }));
    }

    #[test]
    fn running_an_extension_item_plans_its_owner_action_and_a_disabled_one_cannot_run() {
        let enabled = extended(None);
        let wanted = Intent::Send(Command::OwnerAction {
            space: ProjectId::from("p"),
            folder: Some(enabled.0.id.clone()),
            extension: "git".into(),
            action: "git.lock".into(),
            values: Box::new(OwnerValues::bare()),
        });
        let lock = lock_entry_of(&enabled);
        assert!(matches!(lock, Some(MenuEntry::Action { intent, .. }) if intent == wanted));
        let disabled = lock_entry_of(&extended(Some("git.lock")));
        assert!(matches!(disabled, Some(MenuEntry::Unavailable { .. })));
    }

    #[test]
    fn move_to_lists_the_destinations() {
        let (row, context) = chat();
        let entries = row_menu(&row, &context);
        let MenuEntry::Submenu {
            entries: targets, ..
        } = &entries[2]
        else {
            panic!("move to is a submenu");
        };
        assert_eq!(labels(targets), ["src"], "destinations");
    }
}
