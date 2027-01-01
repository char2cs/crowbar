use crate::session::{Command, Intent, MoveTarget, OperationId, Question, Row, RowId, RowKind};
use crate::view::menu::menu_context::MenuContext;
use crate::view::menu::menu_entry::MenuEntry;
use crate::view::menu::row_verb::{RowVerb, owner_discards_failure};

const RENAME: &str = "Rename";
pub(super) const NEW_THREAD: &str = "New thread";
pub(super) const REMOVE: &str = "Remove";

pub(super) fn core_entries(
    row: &Row,
    context: &MenuContext,
) -> Vec<MenuEntry> {
    if let Some(operation) = row.cancellable_operation() {
        return vec![cancel_entry(operation)];
    }
    if row.kind == RowKind::Chat && owner_discards_failure(row) {
        let remove = verb_entry(row, RowVerb::Remove, REMOVE);
        return remove.into_iter().collect();
    }
    rename_entry(row)
        .into_iter()
        .chain(folder_entry(row))
        .chain(RowVerb::thread_of(row).and_then(|verb| verb_entry(row, verb, NEW_THREAD)))
        .chain(move_entries(row, context))
        .chain(RowVerb::removal_of(row).and_then(|verb| verb_entry(row, verb, REMOVE)))
        .collect()
}

fn cancel_entry(operation: OperationId) -> MenuEntry {
    let command = Command::CancelOperation(operation);
    MenuEntry::action("Cancel", Intent::Send(command))
}

pub(super) fn verb_entry(
    row: &Row,
    verb: RowVerb,
    label: &str,
) -> Option<MenuEntry> {
    let intent = verb.intent(row)?;
    Some(MenuEntry::action(label, intent))
}

fn rename_entry(row: &Row) -> Option<MenuEntry> {
    if has_lead_badge(row) {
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
    row: &RowId,
) -> Option<[MenuEntry; 2]> {
    let title = context.running.as_deref()?;
    let question = Question::kill(row.clone(), title);
    let kill = MenuEntry::action("Kill agent", Intent::Ask(question));
    Some([MenuEntry::Separator, kill])
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn move_to_lists_the_destinations() {
        let row = Row::new("c", RowKind::Chat, 2, "hi");
        let target = MoveTarget {
            id: RowId::from("f"),
            label: "src".into(),
            kind: RowKind::Folder,
        };
        let context = MenuContext {
            targets: vec![target.clone()],
            ..MenuContext::default()
        };
        let command = Command::MoveTo {
            row: row.id.clone(),
            target: target.id,
        };
        let move_to = MenuEntry::Submenu {
            label: "Move to…".into(),
            entries: vec![MenuEntry::action("src", Intent::Send(command))],
        };
        assert!(core_entries(&row, &context).contains(&move_to));
    }
}
