use crate::session::{Row, RowKind};
use crate::view::tree::reorder::drop::drop_modes::DropModes;

impl DropModes {
    #[must_use]
    pub fn reaches_the_top(
        rows: &[Row],
        subject: usize,
    ) -> bool {
        let dragged = rows.get(subject);
        let goes = dragged.is_some_and(|row| !is_busy(row) && !row.stays_put());
        goes && reaches(rows, subject, None)
    }
}

pub(super) fn reaches(
    rows: &[Row],
    subject: usize,
    into: Option<usize>,
) -> bool {
    let from = holder_index(rows, subject);
    let keeps_branch = rows.get(subject).is_some_and(is_user_folder);
    let leaves_branch = keeps_branch && branch_of(rows, into) != branch_of(rows, from);
    let is_home = home_of(rows, into) == home_of(rows, from);
    is_free(rows, subject) || (is_home && !leaves_branch)
}

pub(super) fn is_free(
    rows: &[Row],
    index: usize,
) -> bool {
    let thread = rows.get(index).is_some_and(|row| row.kind == RowKind::Chat);
    thread
        && rows
            .iter()
            .enumerate()
            .skip(index)
            .take_while(|(at, _)| *at == index || is_inside(rows, index, *at))
            .all(|(_, row)| row.owner.is_none())
}

pub(super) fn home_of(
    rows: &[Row],
    index: Option<usize>,
) -> Option<usize> {
    let roots = chain_of(rows, index).filter(|at| rows.get(*at).is_some_and(|row| row.owned_root));
    roots.last()
}

fn branch_of(
    rows: &[Row],
    index: Option<usize>,
) -> Option<usize> {
    chain_of(rows, index).find(|at| rows.get(*at).is_some_and(|row| row.owner.is_some()))
}

fn chain_of(
    rows: &[Row],
    index: Option<usize>,
) -> impl Iterator<Item = usize> {
    std::iter::successors(index, |at| holder_index(rows, *at))
}

fn is_user_folder(row: &Row) -> bool {
    row.kind == RowKind::Folder && row.owner.is_none()
}

pub(super) fn holder_index(
    rows: &[Row],
    index: usize,
) -> Option<usize> {
    let depth = rows.get(index)?.depth;
    let above = rows.get(..index)?;
    above.iter().rposition(|row| row.depth < depth)
}

pub(super) fn is_inside(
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

pub(super) fn is_busy(row: &Row) -> bool {
    row.operation.is_some()
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::{Operation, OperationPhase};

    fn rows() -> Vec<Row> {
        let folder = |id: &str, depth: u8| Row::new(id, RowKind::Folder, depth, id);
        let chat = |id: &str, depth: u8| Row::new(id, RowKind::Chat, depth, id);
        let mut rows = vec![
            folder("repo", 0),
            chat("own", 1),
            chat("worktree", 1),
            folder("notes", 1),
            folder("plans", 0),
            folder("summer", 1),
            folder("busy", 1),
            folder("off", 1),
        ];
        for at in [0, 2, 7] {
            rows[at].owner = Some("git".into());
        }
        rows[0].owned_root = true;
        rows[7].owner_off = Some("Git".into());
        rows[6].operation = Some(Operation {
            label: "New folder".into(),
            phase: OperationPhase::Running,
            id: None,
            detail: None,
            dismissible: true,
        });
        rows
    }

    #[test]
    fn what_may_leave_its_folder_reaches_the_top() {
        const CASES: [(&str, usize, bool); 7] = [
            ("a thread in a repo", 1, true),
            ("a folder in a folder", 5, true),
            ("a worktree's thread", 2, false),
            ("a folder in a repo", 3, false),
            ("a busy folder", 6, false),
            ("an off folder", 7, false),
            ("nothing", 9, false),
        ];
        for (name, subject, reaches) in CASES {
            let rows = rows();
            assert_eq!(
                DropModes::reaches_the_top(&rows, subject),
                reaches,
                "{name}"
            );
        }
    }
}
