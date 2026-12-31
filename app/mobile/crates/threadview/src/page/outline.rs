use sidebar::{Deadline, RemovalTray, Row, RowKind};

use crate::page::line::Line;
use crate::page::place::Place;
use crate::page::tally::Tally;

pub(crate) const NO_THREADS: &str = "No threads yet.";

pub(crate) struct Outline<'a> {
    rows: &'a [Row],
    tray: &'a RemovalTray,
    base: u8,
    beneath_a_heading: u8,
    stands_alone: bool,
    closed: Option<u8>,
}

impl<'a> Outline<'a> {
    pub(crate) fn lines(
        rows: &'a [Row],
        place: &Place,
        tray: &'a RemovalTray,
    ) -> Vec<Line> {
        let parent = parent_of(rows, place);
        let depth = parent.and_then(|at| rows.get(at)).map(|row| row.depth);
        let first = parent.map_or(0, |at| at + 1);
        let inside = rows
            .iter()
            .enumerate()
            .skip(first)
            .take_while(|(_, row)| depth.is_none_or(|depth| row.depth > depth));
        let base = depth.map_or(0, |depth| depth + 1);
        let is_alone = |(_, row): (usize, &Row)| {
            row.depth == base && row.kind == RowKind::Chat && row.owner.is_none()
        };
        let mut outline = Self {
            rows,
            tray,
            base,
            stands_alone: inside.clone().any(is_alone),
            beneath_a_heading: 0,
            closed: None,
        };
        inside
            .flat_map(|(at, row)| outline.lines_of(at, row))
            .flatten()
            .collect()
    }

    fn lines_of(
        &mut self,
        at: usize,
        row: &Row,
    ) -> [Option<Line>; 2] {
        if self.closed.is_some_and(|depth| row.depth > depth) {
            return [None, None];
        }
        self.closed = None;
        if row.depth <= self.base {
            self.beneath_a_heading = 0;
        }
        let indent = row.depth.saturating_sub(self.base + self.beneath_a_heading);
        if let Some(hold) = self.tray.get(&row.id) {
            self.closed = Some(row.depth);
            let stays = hold.deadline != Deadline::Committed;
            return [stays.then_some(Line::Gone { at, indent }), None];
        }
        if self.is_heading(row) {
            self.beneath_a_heading = 1;
            return [Some(Line::Heading { at }), self.nothing_beneath(at, row)];
        }
        if row.is_container() {
            self.closed = Some(row.depth);
            let tally = Tally::of(self.rows, at);
            return [Some(Line::Folder { at, indent, tally }), None];
        }
        [Some(Line::Thread { at, indent }), None]
    }

    fn is_heading(
        &self,
        row: &Row,
    ) -> bool {
        let is_direct = row.depth == self.base && self.base > 0;
        let is_owned = row.owner.is_some() && row.view.is_none() && !row.owned_root;
        is_direct && is_owned && row.kind == RowKind::Folder
    }

    fn nothing_beneath(
        &self,
        at: usize,
        row: &Row,
    ) -> Option<Line> {
        if self.stands_alone {
            return None;
        }
        let next = self.rows.get(at + 1);
        let is_empty = next.is_none_or(|next| next.depth <= row.depth);
        is_empty.then(|| Line::Note(NO_THREADS.to_owned()))
    }
}

fn parent_of(
    rows: &[Row],
    place: &Place,
) -> Option<usize> {
    let Place::Inside(id) = place else {
        return None;
    };
    rows.iter().position(|row| &row.id == id)
}

#[cfg(test)]
mod tests {
    use std::time::Instant;

    use sidebar::{RowId, Tree};

    use super::*;
    use crate::test_support::rows::{branch, home, repository, thread};

    fn drawn(
        place: &Place,
        tree: &Tree,
    ) -> Vec<String> {
        drawn_of(&home(), place, tree)
    }

    fn drawn_of(
        rows: &[Row],
        place: &Place,
        tree: &Tree,
    ) -> Vec<String> {
        let name = |at: usize| rows.get(at).map_or("", |row| row.label.as_str());
        Outline::lines(rows, place, tree.removals().tray())
            .iter()
            .map(|line| match line {
                Line::Folder { at, tally, .. } => format!("{} {}", name(*at), tally.threads),
                Line::Thread { at, indent } => format!("{indent} {}", name(*at)),
                Line::Heading { at } => format!("# {}", name(*at)),
                Line::Gone { at, .. } => format!("- {}", name(*at)),
                Line::Note(text) => text.clone(),
                _ => String::new(),
            })
            .collect()
    }

    #[test]
    fn a_page_shows_its_own_rows_and_leaves_what_is_deeper_to_the_next() {
        let inside = |id: &str| Place::Inside(RowId::from(id));
        let cases: [(Place, &[&str]); 5] = [
            (Place::Home, &["crowbar 4", "Ideas 2", "0 Lock files"]),
            (
                inside("crowbar"),
                &[
                    "# main",
                    "0 Sync the drafts",
                    "1 Why it stops",
                    "Later 1",
                    "# release",
                    "0 Release notes",
                    "# old",
                    NO_THREADS,
                ],
            ),
            (inside("later"), &["0 Dark mode"]),
            (inside("ideas"), &["0 A game", "0 A map"]),
            (inside("old"), &[]),
        ];
        for (place, wanted) in cases {
            assert_eq!(drawn(&place, &Tree::default()), wanted, "{place:?}");
        }
    }

    #[test]
    fn a_thread_that_stands_beside_the_branches_is_not_denied_by_an_empty_one() {
        let mut rows = vec![
            repository("lighthouse", "lighthouse"),
            branch("main", "main"),
        ];
        let page = Place::Inside(RowId::from("lighthouse"));
        let empty = drawn_of(&rows, &page, &Tree::default());
        assert_eq!(empty, ["# main", NO_THREADS]);
        rows.push(thread("waits", 1, "Waits"));
        let held = drawn_of(&rows, &page, &Tree::default());
        assert_eq!(held, ["# main", "0 Waits"]);
    }

    #[test]
    fn a_removed_row_stays_crossed_out_with_what_is_in_it_until_it_is_gone() {
        let rows = home();
        let folder = rows.iter().find(|row| row.id.as_str() == "ideas");
        let mut tree = Tree::default();
        tree.request_removal(folder.expect("the folder"), Instant::now());
        assert_eq!(
            drawn(&Place::Home, &tree),
            ["crowbar 4", "- Ideas", "0 Lock files"]
        );
        tree.hide_removal(&RowId::from("ideas"));
        assert_eq!(drawn(&Place::Home, &tree), ["crowbar 4", "0 Lock files"]);
    }
}
