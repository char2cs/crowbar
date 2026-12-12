use sidebar::{Command, Intent, Lock, Row, RowKind, WorkspaceStatus};

use crate::overlays::MenuEntry;

pub(super) fn with_git(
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

pub(super) fn git_entries(row: &Row) -> Vec<MenuEntry> {
    lock_entry(row)
        .into_iter()
        .chain(repo_entries(row))
        .collect()
}

fn repo_entries(row: &Row) -> Vec<MenuEntry> {
    if row.kind != RowKind::RepoHeader {
        return Vec::new();
    }
    let id = &row.id;
    let import = Intent::Send(Command::ImportBranches(id.clone()));
    let mut entries = vec![MenuEntry::action("Import branches", import)];
    if row.owner.is_none() {
        entries.push(MenuEntry::action(
            "Delete Repo",
            Intent::RequestRemoval(id.clone()),
        ));
    }
    entries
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
