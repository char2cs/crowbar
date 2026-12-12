use sidebar::{
    Command, Intent, Lock, MenuContext, MoveTarget, Question, Row, RowKind, WorkspaceStatus,
};

use crate::overlays::MenuEntry;

pub(crate) fn row_menu(
    row: &Row,
    context: &MenuContext,
) -> Vec<MenuEntry> {
    let core = rename_entry(row)
        .into_iter()
        .chain(std::iter::once(folder_entry(row)))
        .chain(move_entries(row, context))
        .collect();
    with_git(core, git_entries(row))
}

fn with_git(
    core: Vec<MenuEntry>,
    git: Vec<MenuEntry>,
) -> Vec<MenuEntry> {
    if core.is_empty() || git.is_empty() {
        return core.into_iter().chain(git).collect();
    }
    core.into_iter()
        .chain(std::iter::once(MenuEntry::Separator))
        .chain(git)
        .collect()
}

fn rename_entry(row: &Row) -> Option<MenuEntry> {
    if is_locked_branch(row) || has_lead_badge(row) {
        return None;
    }
    if is_owner_off(row) {
        return Some(MenuEntry::Unavailable {
            label: "Rename".into(),
        });
    }
    let intent = Intent::StartRename(row.id.clone());
    Some(MenuEntry::action("Rename", intent))
}

fn has_lead_badge(row: &Row) -> bool {
    row.badges.iter().any(|badge| badge.lead)
}

fn is_owner_off(row: &Row) -> bool {
    row.owner.is_some() && row.greyed
}

fn git_entries(row: &Row) -> Vec<MenuEntry> {
    let is_repo = row.kind == RowKind::RepoHeader;
    let import = is_repo.then(|| {
        let intent = Intent::Send(Command::ImportBranches(row.id.clone()));
        MenuEntry::action("Import branches", intent)
    });
    let delete =
        is_repo.then(|| MenuEntry::action("Delete Repo", Intent::RequestRemoval(row.id.clone())));
    lock_entry(row)
        .into_iter()
        .chain(import)
        .chain(delete)
        .collect()
}

fn is_locked_branch(row: &Row) -> bool {
    row.kind == RowKind::Branch && row.lock == Lock::Locked
}

fn is_placeholder(row: &Row) -> bool {
    row.workspace
        .as_ref()
        .is_some_and(|workspace| workspace.status == WorkspaceStatus::Placeholder)
}

fn lock_entry(row: &Row) -> Option<MenuEntry> {
    if row.kind != RowKind::Branch || is_placeholder(row) {
        return None;
    }
    let id = row.id.clone();
    Some(match row.lock {
        Lock::Unlocked => MenuEntry::action("Lock", Intent::Send(Command::Lock(id))),
        Lock::Locked => MenuEntry::action("Unlock", Intent::Send(Command::Unlock(id))),
    })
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
    use sidebar::{RowId, Workspace};
    use slotview::{Badge, Tone};

    fn labels(entries: &[MenuEntry]) -> Vec<String> {
        entries
            .iter()
            .map(|entry| match entry {
                MenuEntry::Action { label, .. }
                | MenuEntry::Submenu { label, .. }
                | MenuEntry::Unavailable { label } => label.clone(),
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
            running: None,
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
        row.greyed = true;
        (row, MenuContext::default())
    }

    fn owned_folder() -> (Row, MenuContext) {
        let mut row = Row::new("f", RowKind::Folder, 0, "Release");
        row.owner = Some("flows".into());
        (row, MenuContext::default())
    }

    const CASES: &[Case] = &[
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
