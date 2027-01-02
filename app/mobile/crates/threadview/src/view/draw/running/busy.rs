use sidebar::{Activity, Attention, Project, ProjectTree, RemovalTray, Row, RowId, RowKind};

pub(crate) struct Busy {
    pub(crate) space: Project,
    pub(crate) threads: Vec<(Row, String)>,
}

impl Busy {
    pub(crate) fn of(
        space: &Project,
        tree: &ProjectTree,
        tray: &RemovalTray,
    ) -> Self {
        let leaving = leaving(tree, tray);
        let threads = tree.rows.iter().enumerate();
        let threads = threads.filter(|(_, row)| is_busy(row) && !leaving.contains(&row.id));
        let threads = threads.map(|(at, row)| (row.clone(), within(&tree.rows, at)));
        let mut threads: Vec<_> = threads.collect();
        threads.sort_by_key(|(row, _)| row.attention != Attention::Needed);
        Self {
            space: space.clone(),
            threads,
        }
    }

    pub(crate) fn matching(
        &self,
        sought: &str,
    ) -> impl Iterator<Item = &Row> {
        let sought = sought.trim().to_lowercase();
        let is_here = self.space.name.to_lowercase().contains(&sought);
        let found = self.threads.iter().filter(move |(row, within)| {
            let name = row.shown_label().to_lowercase();
            is_here || name.contains(&sought) || within.contains(&sought)
        });
        found.map(|(row, _)| row)
    }
}

pub(crate) fn elsewhere(others: &[&Busy]) -> Option<String> {
    let busy = others.iter().filter(|one| !one.threads.is_empty());
    let count: usize = busy.clone().map(|one| one.threads.len()).sum();
    let names: Vec<_> = busy.map(|one| one.space.name.as_str()).collect();
    match names.as_slice() {
        [] => None,
        [one] => Some(format!("{count} in {one}")),
        [one, other] => Some(format!("{count} in {one} and {other}")),
        more => Some(format!("{count} in {} spaces", more.len())),
    }
}

fn is_busy(row: &Row) -> bool {
    let works = row.activity == Activity::Working;
    let waits = row.attention == Attention::Needed;
    row.kind == RowKind::Chat && (works || waits)
}

fn leaving(
    tree: &ProjectTree,
    tray: &RemovalTray,
) -> Vec<RowId> {
    let held = tree
        .rows
        .iter()
        .filter_map(|row| Some((row, tray.get(&row.id)?)));
    let taken = held.flat_map(|(row, hold)| match hold.run {
        Some(_) => tree.subtree(&row.id),
        None => tree.taken_with(row),
    });
    taken.collect()
}

fn within(
    rows: &[Row],
    at: usize,
) -> String {
    let below = rows.get(at).map_or(0, |row| row.depth);
    let above = rows.iter().take(at).rev().scan(below, |depth, row| {
        let holds = row.depth < *depth;
        *depth = row.depth.min(*depth);
        Some(holds.then_some(row))
    });
    let folders = above.flatten().filter(|row| row.is_container());
    let names: Vec<_> = folders.map(|row| row.label.to_lowercase()).collect();
    names.join("\n")
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::rows::{home, waiting, working};
    use crate::test_support::shell::project;

    fn running(
        name: &str,
        rows: Vec<Row>,
    ) -> Busy {
        let tree = ProjectTree {
            rows,
            ..ProjectTree::default()
        };
        Busy::of(&project("here", name), &tree, &RemovalTray::default())
    }

    fn found<'a>(
        running: &'a Busy,
        sought: &str,
    ) -> Vec<&'a str> {
        let rows = running.matching(sought);
        rows.map(|row| row.id.as_str()).collect()
    }

    #[test]
    fn a_thread_is_found_by_its_name_its_space_and_the_folders_above_it() {
        const ALL: &[&str] = &["map", "drafts", "stops", "dark"];
        const CASES: [(&str, &[&str]); 8] = [
            ("", ALL),
            (" HOME ", ALL),
            ("why", &["stops"]),
            ("later", &["dark"]),
            ("crowbar", &["drafts", "stops", "dark"]),
            ("ideas", &["map"]),
            ("sync", &["drafts"]),
            ("release", &[]),
        ];
        let rows = working(home(), &["drafts", "stops", "dark", "crowbar"]);
        let running = running("Home", waiting(rows, &["map"]));
        for (sought, wanted) in CASES {
            assert_eq!(found(&running, sought), wanted, "{sought}");
        }
    }

    #[test]
    fn other_spaces_are_named_as_long_as_there_are_two() {
        type Case = (&'static [(&'static str, usize)], Option<&'static str>);
        const CASES: [Case; 5] = [
            (&[], None),
            (&[("Quiver", 0)], None),
            (&[("Quiver", 2), ("Asynx", 0)], Some("2 in Quiver")),
            (
                &[("Quiver", 2), ("Asynx", 1)],
                Some("3 in Quiver and Asynx"),
            ),
            (
                &[("Quiver", 2), ("Asynx", 1), ("Website", 1)],
                Some("4 in 3 spaces"),
            ),
        ];
        let busy = ["drafts", "stops"];
        for (spaces, wanted) in CASES {
            let spaces = spaces.iter();
            let spaces =
                spaces.map(|(name, count)| running(name, working(home(), &busy[..*count])));
            let spaces: Vec<_> = spaces.collect();
            let others: Vec<_> = spaces.iter().collect();
            assert_eq!(elsewhere(&others).as_deref(), wanted);
        }
    }
}
