mod cause;
mod landing;
mod lineage;
mod seat;
mod settling;
mod taking;

use std::collections::{BTreeSet, HashSet};

use cause::Cause;
use landing::Landing;
use lineage::Lineage;
use settling::Settling;
use taking::Taking;

use crate::session::chats::entry::Row;
use crate::session::chats::entry::RowId;
use crate::session::chats::entry::RowKind;
use crate::session::command::Command;

#[derive(Debug)]
pub(crate) struct Departure<'a> {
    rows: &'a [Row],
    root: usize,
    leaves_folder: bool,
    cause: Cause<'a>,
    lineage: Lineage,
    taken: BTreeSet<usize>,
}

impl<'a> Departure<'a> {
    pub(crate) fn of(
        rows: &'a [Row],
        id: &RowId,
        run: Option<&'a Command>,
    ) -> Option<Self> {
        let root = rows.iter().position(|row| &row.id == id)?;
        let top = rows.get(root)?;
        let cause = Cause::of(top, run);
        let lineage = Lineage::of(rows);
        let taking = Taking {
            rows,
            root,
            cause,
            lineage: &lineage,
        };
        Some(Self {
            rows,
            root,
            leaves_folder: cause.leaves_folder(top),
            cause,
            taken: taking.gone(),
            lineage,
        })
    }

    pub(crate) fn taken(&self) -> Vec<RowId> {
        let rows = self.taken.iter().filter_map(|at| self.rows.get(*at));
        rows.map(|row| row.id.clone()).collect()
    }

    pub(crate) fn settled(
        &self,
        closing: &HashSet<RowId>,
    ) -> Vec<Row> {
        let mut settling = Settling::of(self.rows);
        for at in 0..self.rows.len() {
            self.seat(&mut settling, (at, closing));
        }
        settling.rows()
    }

    fn seat(
        &self,
        settling: &mut Settling<'_>,
        (at, closing): (usize, &HashSet<RowId>),
    ) {
        if self.is_taken(at) && at != self.root {
            let closes = self
                .rows
                .get(at)
                .is_some_and(|row| closing.contains(&row.id));
            return settling.close_in(self.standing_above(at), closes.then_some(at));
        }
        match self.landing_of(at) {
            Landing::InPlace => settling.keep_in(self.standing_above(at), at),
            Landing::LastUnder(parent) => settling.append_to(parent, at),
        }
    }

    fn is_taken(
        &self,
        at: usize,
    ) -> bool {
        self.taken.contains(&at)
    }

    fn stands(
        &self,
        at: usize,
    ) -> bool {
        !self.is_taken(at) || (at == self.root && self.leaves_folder)
    }

    fn standing_above(
        &self,
        at: usize,
    ) -> Option<usize> {
        self.lineage.above(at).find(|above| self.stands(*above))
    }

    fn landing_of(
        &self,
        at: usize,
    ) -> Landing {
        let above = self.standing_above(at);
        let loses_its_parent = self.lineage.parent(at) != above;
        let Some(row) = self.rows.get(at).filter(|_| loses_its_parent) else {
            return Landing::InPlace;
        };
        let hangs_on = self.cause == Cause::Thread && self.is_thread(above);
        match self.lineage.filed_apart(at) {
            Some(home) if !hangs_on => Landing::LastUnder(self.standing_from(home)),
            _ if self.cause.is_plain() => Landing::InPlace,
            _ => self.landing_in_its_owner(row, (at, above)),
        }
    }

    fn landing_in_its_owner(
        &self,
        row: &Row,
        (at, above): (usize, Option<usize>),
    ) -> Landing {
        if row.owner.is_some() {
            return Landing::LastUnder(above);
        }
        let holds_folders =
            |at: &usize| self.rows.get(*at).is_some_and(|row| !row.is_plain_thread());
        let mut standing = self.lineage.above(at).filter(|above| self.stands(*above));
        let folder = standing.find(holds_folders);
        if folder == above || !row.is_container() {
            return Landing::InPlace;
        }
        Landing::LastUnder(folder)
    }

    fn standing_from(
        &self,
        home: usize,
    ) -> Option<usize> {
        if self.stands(home) {
            return Some(home);
        }
        self.standing_above(home)
    }

    fn is_thread(
        &self,
        at: Option<usize>,
    ) -> bool {
        at.and_then(|at| self.rows.get(at))
            .is_some_and(|row| row.kind == RowKind::Chat)
    }
}

#[cfg(test)]
mod tests {
    use slotview::Action;

    use super::*;

    const DISCARD: &str =
        r#"[{"id":"git.discard","extension":"git","placement":"menu","on":"always"}]"#;

    #[derive(Debug, Clone, Copy, PartialEq, Eq)]
    enum Sort {
        Repo,
        Worktree,
        Locked,
        Folder,
        Thread,
    }

    use Sort::{Folder, Locked, Repo, Thread, Worktree};

    type Listed = &'static [(&'static str, u8, Sort)];

    fn row((id, depth, sort): (&str, u8, Sort)) -> Row {
        let kind = match sort {
            Repo | Folder => RowKind::Folder,
            Worktree | Locked | Thread => RowKind::Chat,
        };
        let mut row = Row::new(id, kind, depth, id);
        row.owner = matches!(sort, Repo | Worktree | Locked).then(|| "git".into());
        row.owned_root = sort == Repo;
        if sort == Worktree {
            row.actions = Action::read_all(DISCARD).expect("the declared item");
        }
        row
    }

    fn rows(listed: Listed) -> Vec<Row> {
        listed.iter().copied().map(row).collect()
    }

    fn running(action: &str) -> Command {
        Command::RunHeldRowAction {
            row: RowId::from("gone"),
            extension: "git".into(),
            action: action.into(),
        }
    }

    fn settled(
        departure: &Departure<'_>,
        closing: &[&str],
    ) -> Vec<(String, u8)> {
        let closing = closing.iter().map(|id| RowId::from(*id)).collect();
        let rows = departure.settled(&closing).into_iter();
        rows.map(|row| (row.id.as_str().to_owned(), row.depth))
            .collect()
    }

    fn drawn(lines: &[(&str, u8)]) -> Vec<(String, u8)> {
        let lines = lines.iter();
        lines
            .map(|(id, depth)| ((*id).to_owned(), *depth))
            .collect()
    }

    struct Case {
        name: &'static str,
        listed: Listed,
        run: Option<&'static str>,
        taken: &'static [&'static str],
        left: &'static [(&'static str, u8)],
    }

    const CASES: &[Case] = &[
        Case {
            name: "a thread takes its plain threads and its git threads move up into its place",
            listed: &[
                ("repo", 0, Repo),
                ("gone", 1, Thread),
                ("sub", 2, Thread),
                ("deep", 3, Thread),
                ("below-deep", 4, Worktree),
                ("nested", 2, Worktree),
                ("leaf", 3, Worktree),
                ("talk", 4, Thread),
                ("child", 2, Worktree),
                ("after", 1, Thread),
            ],
            run: None,
            taken: &["gone", "sub", "deep"],
            left: &[
                ("repo", 0),
                ("gone", 1),
                ("below-deep", 1),
                ("nested", 1),
                ("leaf", 2),
                ("talk", 3),
                ("child", 1),
                ("after", 1),
            ],
        },
        Case {
            name: "a folder leaves everything in it one level up",
            listed: &[
                ("gone", 0, Folder),
                ("a", 1, Thread),
                ("b", 2, Thread),
                ("inner", 1, Folder),
                ("c", 2, Thread),
            ],
            run: None,
            taken: &["gone"],
            left: &[("gone", 0), ("a", 0), ("b", 1), ("inner", 0), ("c", 1)],
        },
        Case {
            name: "a deleted thread of a worktree leaves the worktree and its git threads",
            listed: &[
                ("repo", 0, Repo),
                ("gone", 1, Worktree),
                ("sub", 2, Thread),
                ("nested", 2, Worktree),
            ],
            run: None,
            taken: &["gone", "sub"],
            left: &[("repo", 0), ("gone", 1), ("nested", 2)],
        },
        Case {
            name: "a discarded worktree takes the ones in it, spares a locked one and a folder",
            listed: &[
                ("repo", 0, Repo),
                ("gone", 1, Worktree),
                ("talk", 2, Thread),
                ("locked", 2, Locked),
                ("its-talk", 3, Thread),
                ("mine", 2, Folder),
                ("kept", 3, Thread),
                ("inside", 3, Worktree),
                ("other", 1, Worktree),
            ],
            run: Some("git.discard"),
            taken: &["gone", "talk", "inside"],
            left: &[
                ("repo", 0),
                ("gone", 1),
                ("mine", 1),
                ("kept", 2),
                ("other", 1),
                ("locked", 1),
                ("its-talk", 2),
            ],
        },
        Case {
            name: "a removed repository takes even a locked worktree and leaves the user's folder",
            listed: &[
                ("gone", 0, Repo),
                ("talk", 1, Thread),
                ("locked", 1, Locked),
                ("mine", 1, Folder),
                ("kept", 2, Thread),
                ("home", 0, Thread),
            ],
            run: Some("git.remove"),
            taken: &["gone", "talk", "locked"],
            left: &[("gone", 0), ("mine", 0), ("kept", 1), ("home", 0)],
        },
    ];

    #[test]
    fn a_removal_takes_what_the_daemon_deletes_and_settles_the_rest_where_it_puts_it() {
        for case in CASES {
            let rows = rows(case.listed);
            let run = case.run.map(running);
            let departure = Departure::of(&rows, &"gone".into(), run.as_ref()).expect("a row");
            let taken: Vec<RowId> = case.taken.iter().map(|id| RowId::from(*id)).collect();
            assert_eq!(departure.taken(), taken, "{}", case.name);
            assert_eq!(settled(&departure, &[]), drawn(case.left), "{}", case.name);
        }
    }

    #[test]
    fn a_git_thread_filed_in_another_branch_goes_back_to_it_when_no_thread_is_left_above() {
        let top: Listed = &[
            ("main", 0, Worktree),
            ("gone", 0, Thread),
            ("nested", 1, Worktree),
            ("old", 1, Worktree),
        ];
        let below_a_thread: Listed = &[
            ("main", 0, Worktree),
            ("lead", 0, Thread),
            ("gone", 1, Thread),
            ("nested", 2, Worktree),
            ("old", 2, Worktree),
        ];
        let cases = [
            (
                top,
                vec![("main", 0), ("nested", 1), ("gone", 0), ("old", 0)],
            ),
            (
                below_a_thread,
                vec![
                    ("main", 0),
                    ("lead", 0),
                    ("gone", 1),
                    ("nested", 1),
                    ("old", 1),
                ],
            ),
        ];
        for (listed, left) in cases {
            let mut rows = rows(listed);
            let nested = rows.iter_mut().find(|row| row.id == RowId::from("nested"));
            nested.expect("the git thread").filed_in = Some("main".into());
            let departure = Departure::of(&rows, &"gone".into(), None).expect("a row");
            assert_eq!(settled(&departure, &[]), drawn(&left));
        }
    }

    #[test]
    fn a_taken_row_that_still_closes_keeps_its_place_in_the_level_it_leaves() {
        let rows = rows(&[
            ("gone", 0, Thread),
            ("sub", 1, Thread),
            ("nested", 1, Worktree),
        ]);
        let departure = Departure::of(&rows, &"gone".into(), None).expect("a row");
        let left = settled(&departure, &["sub"]);
        assert_eq!(left, drawn(&[("gone", 0), ("sub", 0), ("nested", 0)]));
        assert!(Departure::of(&rows, &"absent".into(), None).is_none());
    }
}
