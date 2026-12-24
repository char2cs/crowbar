use std::collections::{HashMap, HashSet};
use std::rc::Rc;

use sidebar::{ProjectId, Row, RowId};

use crate::panels::chats::Listed;

pub(crate) struct Arrivals {
    read: Listed,
    listed: HashSet<RowId>,
    fresh: HashSet<RowId>,
}

pub(crate) type BySpace = HashMap<ProjectId, Arrivals>;

impl Arrivals {
    fn first(
        listing: &Listed,
        rows: &[Row],
    ) -> Self {
        Self {
            read: Rc::clone(listing),
            listed: rows.iter().map(|row| row.id.clone()).collect(),
            fresh: HashSet::new(),
        }
    }

    fn read(
        &mut self,
        listing: &Listed,
        rows: &[Row],
    ) {
        if Rc::ptr_eq(&self.read, listing) {
            return;
        }
        self.read = Rc::clone(listing);
        let unlisted = rows.iter().filter(|row| !self.listed.contains(&row.id));
        let new: HashSet<RowId> = unlisted.map(|row| row.id.clone()).collect();
        if new.is_empty() {
            return;
        }
        self.listed.extend(new.iter().cloned());
        self.fresh = new;
    }

    pub(crate) fn wait(
        spaces: &mut BySpace,
        project: &ProjectId,
        row: RowId,
    ) {
        if let Some(seen) = spaces.get_mut(project) {
            seen.fresh.insert(row);
        }
    }

    pub(crate) fn arrived(
        spaces: &mut BySpace,
        project: &ProjectId,
        at: (&Listed, &[Row]),
        wanted: Option<&RowId>,
    ) -> Option<RowId> {
        let (listing, rows) = at;
        let Some(seen) = spaces.get_mut(project) else {
            spaces.insert(project.clone(), Self::first(listing, rows));
            return None;
        };
        seen.read(listing, rows);
        seen.fresh.take(wanted?)
    }
}

#[cfg(test)]
mod tests {
    use sidebar::RowKind;

    use super::*;

    fn rows(ids: &[&str]) -> Vec<Row> {
        ids.iter()
            .map(|id| Row::new(*id, RowKind::Chat, 0, *id))
            .collect()
    }

    fn all_but_last(
        spaces: &mut BySpace,
        listings: &[&[&str]],
    ) {
        for listed in &listings[..listings.len() - 1] {
            found(spaces, listed, "");
        }
    }

    fn found(
        spaces: &mut BySpace,
        listed: &[&str],
        current: &str,
    ) -> Option<RowId> {
        let listing: Listed = Rc::from(Vec::new());
        let at = (&listing, &rows(listed)[..]);
        let wanted = RowId::from(current);
        Arrivals::arrived(spaces, &ProjectId::from("p"), at, Some(&wanted))
    }

    type Case = (
        &'static str,
        &'static [&'static [&'static str]],
        &'static str,
        Option<&'static str>,
    );

    const CASES: [Case; 4] = [
        (
            "a row in the latest new ones",
            &[&["a", "b"]],
            "b",
            Some("b"),
        ),
        ("a row the first listing held", &[&["a", "b"]], "a", None),
        ("a current row that is not listed yet", &[&["a"]], "b", None),
        (
            "a row that newer rows came after",
            &[&["a", "b"], &["a", "b", "c"]],
            "b",
            None,
        ),
    ];

    #[test]
    fn a_row_told_to_wait_arrives_again() {
        let mut spaces = BySpace::default();
        found(&mut spaces, &["a"], "");
        let row = found(&mut spaces, &["a", "b"], "b").expect("it arrived");
        Arrivals::wait(&mut spaces, &ProjectId::from("p"), row);
        assert!(found(&mut spaces, &["a", "b"], "b").is_some());
    }

    #[test]
    fn only_a_row_among_the_latest_new_ones_arrives_and_only_once() {
        for (name, listings, current, wanted) in CASES {
            let mut spaces = BySpace::default();
            found(&mut spaces, &["a"], "");
            all_but_last(&mut spaces, listings);
            let last = listings[listings.len() - 1];
            let first = found(&mut spaces, last, current);
            assert_eq!(first.as_ref().map(RowId::as_str), wanted, "{name}");
            assert_eq!(found(&mut spaces, last, current), None, "{name}: only once");
        }
    }
}
