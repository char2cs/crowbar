use std::cmp::Reverse;
use std::collections::HashSet;

use sidebar::{HostId, ProjectId, Row, RowId, RowKind, SearchHit, SearchIndex, SearchSpace};

use crate::page::search::found::Found;

const PER_SPACE: usize = 4;

pub(crate) fn recent(
    spaces: &[SearchSpace],
    (host, active): (&HostId, Option<&ProjectId>),
    opened: &HashSet<RowId>,
) -> Vec<Found> {
    let at = spaces
        .iter()
        .position(|space| &space.host.id == host && Some(&space.project.id) == active)
        .unwrap_or(0);
    let (before, from) = spaces.split_at(at);
    let ordered = from.iter().chain(before);
    ordered
        .flat_map(|space| first_ones(space, (host, opened)))
        .collect()
}

pub(crate) fn matching(
    spaces: &[SearchSpace],
    host: &HostId,
    query: &str,
) -> Vec<Found> {
    let hits = SearchIndex::new(spaces, host).threads_matching(query);
    let found = hits.iter().filter_map(|hit| full_row(spaces, hit));
    found.collect()
}

fn first_ones(
    space: &SearchSpace,
    (shown, opened): (&HostId, &HashSet<RowId>),
) -> Vec<Found> {
    let mut threads: Vec<&Row> = space
        .rows
        .iter()
        .filter(|row| row.kind == RowKind::Chat && row.operation.is_none())
        .collect();
    threads.sort_by_key(|row| Reverse((opened.contains(&row.id), row.made.as_str())));
    let heading = Found::Space {
        project: space.project.clone(),
        host: (&space.host.id != shown).then(|| space.host.name.clone()),
    };
    let rows = threads
        .into_iter()
        .take(PER_SPACE)
        .map(|row| Found::Thread {
            host: space.host.id.clone(),
            space: space.project.id.clone(),
            row: Box::new(row.clone()),
            place: None,
            indent: 1,
        });
    std::iter::once(heading).chain(rows).collect()
}

fn full_row(
    spaces: &[SearchSpace],
    hit: &SearchHit,
) -> Option<Found> {
    let space = spaces
        .iter()
        .find(|space| space.host.id == hit.host && space.project.id == hit.project)?;
    let row = space.rows.iter().find(|row| row.id == hit.row)?;
    Some(Found::Thread {
        host: hit.host.clone(),
        space: hit.project.clone(),
        row: Box::new(row.clone()),
        place: Some(place_of(space, row)),
        indent: 0,
    })
}

fn place_of(
    space: &SearchSpace,
    row: &Row,
) -> String {
    let at = space.rows.iter().position(|one| one.id == row.id);
    let above = space.rows.iter().take(at.unwrap_or(0)).rev();
    let holders = above.scan(row.depth, |depth, one| {
        let holds = one.depth < *depth;
        *depth = one.depth.min(*depth);
        Some(holds.then_some(one))
    });
    let folders: Vec<&Row> = holders.flatten().filter(|one| one.is_container()).collect();
    let repository = folders.iter().find(|one| one.owned_root);
    let inner = repository.map_or_else(
        || folders.iter().rev().map(|one| one.label.as_str()).collect(),
        |one| vec![one.label.as_str()],
    );
    std::iter::once(space.project.name.as_str())
        .chain(inner)
        .collect::<Vec<&str>>()
        .join("/")
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::rows::{home, thread};
    use crate::test_support::shell::{host, project};

    fn aged(mut rows: Vec<Row>) -> Vec<Row> {
        for (at, row) in rows.iter_mut().enumerate() {
            row.made = format!("{at:03}");
        }
        rows
    }

    fn spaces() -> Vec<SearchSpace> {
        let far = vec![thread("deploy", 0, "Deploy the map")];
        vec![
            SearchSpace {
                host: host("here"),
                project: project("here", "home"),
                rows: aged(home()),
            },
            SearchSpace {
                host: host("box"),
                project: project("box", "work"),
                rows: aged(far),
            },
        ]
    }

    fn told(found: &[Found]) -> Vec<String> {
        found
            .iter()
            .map(|one| match one {
                Found::Space { project, host } => {
                    format!("# {} {}", project.name, host.as_deref().unwrap_or("-"))
                },
                Found::Thread { row, place, .. } => {
                    format!("{} {}", row.label, place.as_deref().unwrap_or("-"))
                },
            })
            .collect()
    }

    #[test]
    fn without_words_the_newest_of_each_space_are_there_and_this_space_first() {
        let active = ProjectId::from("work");
        let none = HashSet::new();
        let shown = recent(&spaces(), (&HostId::from("box"), Some(&active)), &none);
        assert_eq!(
            told(&shown),
            [
                "# work -",
                "Deploy the map -",
                "# home here",
                "Lock files -",
                "A map -",
                "A game -",
                "Release notes -",
            ]
        );
    }

    #[test]
    fn open_threads_stand_before_newer_ones_and_only_four_are_shown() {
        type Case = (&'static [&'static str], [&'static str; 4]);
        const CASES: [Case; 3] = [
            (
                &["notes"],
                ["Release notes", "Lock files", "A map", "A game"],
            ),
            (&["dark"], ["Dark mode", "Lock files", "A map", "A game"]),
            (
                &["dark", "map", "notes"],
                ["A map", "Release notes", "Dark mode", "Lock files"],
            ),
        ];
        for (opened, wanted) in CASES {
            let opened = opened.iter().copied().map(RowId::from).collect();
            let found = recent(&spaces(), (&HostId::from("here"), None), &opened);
            let labels: Vec<_> = found.iter().filter_map(at_home).collect();
            assert_eq!(labels, wanted, "{opened:?}");
        }
    }

    fn at_home(found: &Found) -> Option<&str> {
        let Found::Thread { row, space, .. } = found else {
            return None;
        };
        (space.as_str() == "home").then_some(row.label.as_str())
    }

    #[test]
    fn words_find_threads_on_every_host_and_say_where_they_are() {
        const CASES: [(&str, &[&str]); 4] = [
            ("map", &["A map home/Ideas", "Deploy the map work"]),
            ("release", &["Release notes home/crowbar"]),
            ("later", &["Dark mode home/crowbar"]),
            ("nothing", &[]),
        ];
        for (query, wanted) in CASES {
            let found = matching(&spaces(), &HostId::from("here"), query);
            assert_eq!(told(&found), wanted, "{query}");
        }
    }
}
