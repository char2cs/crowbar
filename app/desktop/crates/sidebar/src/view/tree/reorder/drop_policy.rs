use crate::session::Row;
use crate::view::tree::reorder::drop_modes::DropModes;

impl DropModes {
    pub fn allowed(
        rows: &[Row],
        subject: usize,
        target: usize,
    ) -> Self {
        let (Some(dragged), Some(over)) = (rows.get(subject), rows.get(target)) else {
            return DropModes::NONE;
        };
        let blocked = subject == target || is_busy(dragged) || is_busy(over);
        let stays = is_inside(rows, subject, target) || dragged.stays_put();
        if blocked || stays {
            return DropModes::NONE;
        }
        let into = modes_while_on(Some(over), DropModes::INTO);
        let beside = modes_while_on(holder_of(rows, target), DropModes::BESIDE);
        into.with(beside)
    }
}

fn modes_while_on(
    folder: Option<&Row>,
    modes: DropModes,
) -> DropModes {
    if folder.is_some_and(|folder| folder.owner_off.is_some()) {
        return DropModes::NONE;
    }
    modes
}

fn holder_of(
    rows: &[Row],
    index: usize,
) -> Option<&Row> {
    let depth = rows.get(index)?.depth;
    let above = rows.get(..index)?.iter().rev();
    above.into_iter().find(|row| row.depth < depth)
}

fn is_busy(row: &Row) -> bool {
    row.operation.is_some()
}

fn is_inside(
    rows: &[Row],
    ancestor: usize,
    index: usize,
) -> bool {
    let Some(root) = rows.get(ancestor) else {
        return false;
    };
    index > ancestor
        && rows
            .iter()
            .skip(ancestor + 1)
            .take(index - ancestor)
            .all(|row| row.depth > root.depth)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::Operation;
    use crate::session::OperationPhase;
    use crate::session::RowKind;

    fn tree() -> Vec<Row> {
        vec![
            Row::new("f", RowKind::Folder, 0, "src"),
            Row::new("c1", RowKind::Chat, 1, "one"),
            Row::new("c2", RowKind::Chat, 0, "two"),
            Row::new("g", RowKind::Folder, 0, "docs"),
        ]
    }

    type Setup = fn(&mut [Row]);

    fn untouched(_: &mut [Row]) {}

    fn busy_folder(rows: &mut [Row]) {
        rows[0].operation = Some(Operation {
            label: "New folder".into(),
            phase: OperationPhase::Running,
            id: None,
            detail: None,
            dismissible: true,
        });
    }

    fn off_folder(rows: &mut [Row]) {
        rows[0].owner = Some("git".into());
        rows[0].owner_off = Some("Git".into());
        rows[1].owner_off = Some("Git".into());
    }

    fn off_thread(rows: &mut [Row]) {
        rows[2].owner_off = Some("Git".into());
    }

    fn off_worktree_thread(rows: &mut [Row]) {
        rows[2].owner = Some("git".into());
        rows[2].owner_off = Some("Git".into());
    }

    fn user_folder_in_off(rows: &mut [Row]) {
        rows[3].owner_off = Some("Git".into());
    }

    type Case = (&'static str, Setup, (usize, usize), DropModes);

    const CASES: &[Case] = &[
        ("chat over folder", untouched, (1, 0), DropModes::ALL),
        ("chat over chat", untouched, (1, 2), DropModes::ALL),
        ("folder over folder", untouched, (0, 3), DropModes::ALL),
        ("self", untouched, (0, 0), DropModes::NONE),
        ("own child", untouched, (0, 1), DropModes::NONE),
        ("target busy", busy_folder, (2, 0), DropModes::NONE),
        ("subject busy", busy_folder, (0, 2), DropModes::NONE),
        ("unknown target", untouched, (0, 9), DropModes::NONE),
        (
            "beside a top off folder",
            off_folder,
            (2, 0),
            DropModes::BESIDE,
        ),
        (
            "beside a row in an off folder",
            off_folder,
            (2, 1),
            DropModes::NONE,
        ),
        ("an off folder stays", off_folder, (0, 3), DropModes::NONE),
        ("a thread row leaves it", off_folder, (1, 2), DropModes::ALL),
        (
            "an off worktree's thread row stays",
            off_worktree_thread,
            (2, 3),
            DropModes::NONE,
        ),
        ("into an off thread", off_thread, (1, 2), DropModes::BESIDE),
        (
            "a user folder stays in it",
            user_folder_in_off,
            (3, 1),
            DropModes::NONE,
        ),
    ];

    #[test]
    fn drops_follow_the_placement_rules() {
        for (name, setup, (subject, target), expected) in CASES {
            let mut rows = tree();
            setup(&mut rows);
            assert_eq!(
                DropModes::allowed(&rows, *subject, *target),
                *expected,
                "{name}"
            );
        }
    }
}
