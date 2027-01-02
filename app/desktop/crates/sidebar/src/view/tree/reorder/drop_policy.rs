use crate::session::OperationPhase;
use crate::session::Row;
use crate::session::RowKind;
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
        let blocked = subject == target || is_busy(dragged) || is_running(over);
        let stays = is_inside(rows, subject, target) || dragged.stays_put();
        if blocked || stays {
            return DropModes::NONE;
        }
        let from = holder_index(rows, subject);
        let home = home_of(rows, from);
        let held_by = holder_index(rows, target);
        let keeps_branch = rows.get(subject).is_some_and(is_user_folder);
        let free = is_free(rows, subject);
        let reaches = |into: Option<usize>| {
            let leaves_branch = keeps_branch && branch_of(rows, into) != branch_of(rows, from);
            let onto = into.and_then(|at| rows.get(at));
            let hangs_on_a_thread = keeps_branch && onto.is_some_and(Row::is_plain_thread);
            free || (home_of(rows, into) == home && !leaves_branch && !hangs_on_a_thread)
        };
        let mut modes = DropModes::NONE;
        if !is_busy(over) && reaches(Some(target)) {
            modes = modes_while_on(Some(over), DropModes::INTO);
        }
        if !reaches(held_by) {
            return modes;
        }
        let holder = held_by.and_then(|index| rows.get(index));
        modes.with(modes_while_on(holder, DropModes::BESIDE))
    }

    #[must_use]
    pub fn leaves_home(
        rows: &[Row],
        subject: usize,
        target: usize,
    ) -> bool {
        let from = holder_index(rows, subject);
        !is_free(rows, subject) && home_of(rows, from) != home_of(rows, Some(target))
    }
}

fn is_free(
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

fn modes_while_on(
    folder: Option<&Row>,
    modes: DropModes,
) -> DropModes {
    if folder.is_some_and(|folder| folder.owner_off.is_some()) {
        return DropModes::NONE;
    }
    modes
}

fn holder_index(
    rows: &[Row],
    index: usize,
) -> Option<usize> {
    let depth = rows.get(index)?.depth;
    let above = rows.get(..index)?;
    above.iter().rposition(|row| row.depth < depth)
}

fn home_of(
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

fn is_busy(row: &Row) -> bool {
    row.operation.is_some()
}

fn is_running(row: &Row) -> bool {
    let phase = row.operation.as_ref().map(|operation| &operation.phase);
    matches!(phase, Some(OperationPhase::Running))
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

    fn failed_chat(rows: &mut [Row]) {
        let reason = "no".into();
        rows[2].operation = Some(Operation {
            label: "New thread".into(),
            phase: OperationPhase::Failed { reason },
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

    fn two_repos(rows: &mut [Row]) {
        for at in [0, 3] {
            rows[at].owner = Some("git".into());
            rows[at].owned_root = true;
        }
    }

    fn branch_in_a_user_folder_of_a_repo(rows: &mut [Row]) {
        two_repos(rows);
        rows[1].owner = Some("git".into());
        rows[1].owned_root = true;
        rows[2].depth = 1;
    }

    fn worktree_thread_in_a_repo(rows: &mut [Row]) {
        two_repos(rows);
        rows[1].owner = Some("git".into());
    }

    fn worktree_below_a_thread(rows: &mut [Row]) {
        two_repos(rows);
        rows[2].depth = 2;
        rows[2].owner = Some("git".into());
    }

    fn thread_below_a_worktree_thread(rows: &mut [Row]) {
        worktree_thread_in_a_repo(rows);
        rows[2].depth = 2;
    }

    fn user_folder_beside_a_branch(rows: &mut [Row]) {
        rows[2].owner = Some("git".into());
    }

    fn thread_below_a_thread(rows: &mut [Row]) {
        rows[2].depth = 2;
    }

    fn git_thread_below_a_thread(rows: &mut [Row]) {
        rows[2].depth = 2;
        rows[2].owner = Some("git".into());
    }

    fn user_folder_in_a_worktree_thread(rows: &mut [Row]) {
        rows[1].owner = Some("git".into());
        rows[2].depth = 2;
        rows[3].depth = 2;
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
        (
            "beside a failed row",
            failed_chat,
            (0, 2),
            DropModes::BESIDE,
        ),
        ("a failed row stays", failed_chat, (2, 0), DropModes::NONE),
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
        ("into another repo", two_repos, (1, 3), DropModes::ALL),
        ("out of its repo", two_repos, (1, 2), DropModes::ALL),
        ("into a repo from home", two_repos, (2, 0), DropModes::ALL),
        (
            "a worktree thread stays in its repo",
            worktree_thread_in_a_repo,
            (1, 3),
            DropModes::NONE,
        ),
        (
            "so does a thread holding one below it",
            worktree_below_a_thread,
            (1, 3),
            DropModes::NONE,
        ),
        (
            "a thread below a worktree thread leaves",
            thread_below_a_worktree_thread,
            (2, 3),
            DropModes::ALL,
        ),
        ("a repo into a repo", two_repos, (0, 3), DropModes::BESIDE),
        (
            "a branch in a user folder is in the folder's home",
            branch_in_a_user_folder_of_a_repo,
            (2, 1),
            DropModes::ALL,
        ),
        (
            "a user folder cannot enter a branch",
            user_folder_beside_a_branch,
            (3, 2),
            DropModes::BESIDE,
        ),
        (
            "a user folder cannot hang below a thread",
            untouched,
            (0, 2),
            DropModes::BESIDE,
        ),
        (
            "nor beside a thread that does",
            thread_below_a_thread,
            (3, 2),
            DropModes::NONE,
        ),
        (
            "nor beside a git thread that does",
            git_thread_below_a_thread,
            (3, 2),
            DropModes::NONE,
        ),
        (
            "a user folder may hang below its own worktree thread",
            user_folder_in_a_worktree_thread,
            (3, 1),
            DropModes::INTO,
        ),
        (
            "and beside a thread there",
            user_folder_in_a_worktree_thread,
            (3, 2),
            DropModes::BESIDE,
        ),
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
