use crate::shell::{Host, HostId, Row, RowKind};

use super::{HitKind, SearchHit, SearchSpace};

/// Every repository, branch and thread of the spaces, ready to match a query.
#[derive(Debug, Clone, Default)]
pub struct SearchIndex {
    entries: Vec<(String, SearchHit)>,
}

impl SearchIndex {
    /// Indexes `spaces`; a host other than `shown` is named in the detail of its hits.
    pub fn new(
        spaces: &[SearchSpace],
        shown: &HostId,
    ) -> Self {
        let entries = spaces
            .iter()
            .flat_map(|space| space_entries(space, shown))
            .collect();
        Self { entries }
    }

    /// The hits whose title or detail contains `query`, ignoring case; a blank query matches nothing.
    pub fn matching(
        &self,
        query: &str,
    ) -> Vec<SearchHit> {
        let needle = query.trim().to_lowercase();
        if needle.is_empty() {
            return Vec::new();
        }
        self.entries
            .iter()
            .filter(|(text, _)| text.contains(needle.as_str()))
            .map(|(_, hit)| hit.clone())
            .collect()
    }
}

fn space_entries(
    space: &SearchSpace,
    shown: &HostId,
) -> Vec<(String, SearchHit)> {
    space
        .rows
        .iter()
        .enumerate()
        .filter_map(|(at, row)| {
            let above = space.rows.get(..at).unwrap_or_default();
            entry(space, shown, above, row)
        })
        .collect()
}

fn entry(
    space: &SearchSpace,
    shown: &HostId,
    above: &[Row],
    row: &Row,
) -> Option<(String, SearchHit)> {
    let kind = HitKind::of(row.kind)?;
    let detail = detail(kind, space, above, row);
    let matched = format!("{} {detail}", row.label).to_lowercase();
    let hit = SearchHit {
        kind,
        host: space.host.id.clone(),
        project: space.project.id.clone(),
        row: row.id.clone(),
        title: row.label.clone(),
        detail: format!("{detail}{}", host_suffix(&space.host, shown)),
        mark: row
            .mark
            .clone()
            .unwrap_or_else(|| space.project.mark.clone()),
    };
    Some((matched, hit))
}

fn host_suffix(
    host: &Host,
    shown: &HostId,
) -> String {
    if &host.id == shown {
        return String::new();
    }
    format!(" · {}", host.name)
}

fn detail(
    kind: HitKind,
    space: &SearchSpace,
    above: &[Row],
    row: &Row,
) -> String {
    let ancestry = ancestors(above, row.depth);
    let owner = label_of(&ancestry, RowKind::RepoHeader).unwrap_or(space.project.name.as_str());
    match kind {
        HitKind::Repository => "repository".to_owned(),
        HitKind::Branch => owner.to_owned(),
        HitKind::Thread => thread_detail(owner, label_of(&ancestry, RowKind::Branch)),
    }
}

fn thread_detail(
    owner: &str,
    branch: Option<&str>,
) -> String {
    match branch {
        Some(branch) => format!("{owner} · {branch}"),
        None => owner.to_owned(),
    }
}

fn ancestors(
    above: &[Row],
    depth: u8,
) -> Vec<&Row> {
    let mut level = depth;
    above
        .iter()
        .rev()
        .filter_map(|row| {
            let parent = (row.depth < level).then_some(row)?;
            level = parent.depth;
            Some(parent)
        })
        .collect()
}

fn label_of<'a>(
    ancestry: &[&'a Row],
    kind: RowKind,
) -> Option<&'a str> {
    ancestry
        .iter()
        .find(|row| row.kind == kind)
        .map(|row| row.label.as_str())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::shell::{HostKind, HostState, Mark, Project, ProjectId};

    type Check = fn();

    const CASES: [Check; 5] = [
        a_query_matches_title_and_detail_ignoring_case_across_hosts,
        a_host_name_alone_matches_nothing,
        a_blank_query_matches_nothing,
        folders_are_never_hits,
        details_follow_the_row_kind,
    ];

    #[test]
    fn every_search_case_holds() {
        for check in CASES {
            check();
        }
    }

    fn host(
        id: &str,
        name: &str,
    ) -> Host {
        Host {
            id: HostId::from(id),
            name: name.into(),
            kind: HostKind::Local,
            state: HostState::Up,
            endpoint: None,
        }
    }

    fn space(
        host: &Host,
        project: &str,
        name: &str,
        rows: Vec<Row>,
    ) -> SearchSpace {
        let project = Project {
            id: ProjectId::from(project),
            name: name.into(),
            mark: Mark::Fallback,
            host: host.id.clone(),
        };
        SearchSpace {
            host: host.clone(),
            project,
            rows,
        }
    }

    fn row(
        id: &str,
        kind: RowKind,
        depth: u8,
        label: &str,
    ) -> Row {
        Row::new(id, kind, depth, label)
    }

    fn index(spaces: &[SearchSpace]) -> SearchIndex {
        SearchIndex::new(spaces, &HostId::from("local"))
    }

    fn summary(hits: &[SearchHit]) -> Vec<(HitKind, &str, &str)> {
        hits.iter()
            .map(|hit| (hit.kind, hit.title.as_str(), hit.detail.as_str()))
            .collect()
    }

    fn a_query_matches_title_and_detail_ignoring_case_across_hosts() {
        let local = host("local", "This computer");
        let remote = host("box", "build-box");
        let checkout = space(
            &local,
            "checkout",
            "checkout",
            vec![
                row("repo", RowKind::RepoHeader, 0, "checkout"),
                row("main", RowKind::Branch, 1, "main"),
                row("thread", RowKind::Chat, 2, "Explain the ledger"),
            ],
        );
        let asynx = space(
            &remote,
            "asynx",
            "asynx",
            vec![
                row("repo", RowKind::RepoHeader, 0, "asynx"),
                row("ledger", RowKind::Branch, 1, "feature/ledger-stores"),
            ],
        );
        let hits = index(&[checkout, asynx]).matching("LEDGER");
        assert_eq!(
            summary(&hits),
            vec![
                (HitKind::Thread, "Explain the ledger", "checkout · main"),
                (
                    HitKind::Branch,
                    "feature/ledger-stores",
                    "asynx · build-box"
                ),
            ]
        );
    }

    fn a_host_name_alone_matches_nothing() {
        let remote = host("box", "build-box");
        let spaces = [space(
            &remote,
            "asynx",
            "asynx",
            vec![row("repo", RowKind::RepoHeader, 0, "asynx")],
        )];
        assert_eq!(index(&spaces).matching("build-box"), Vec::new());
    }

    fn a_blank_query_matches_nothing() {
        let local = host("local", "This computer");
        let spaces = [space(
            &local,
            "p",
            "p",
            vec![row("repo", RowKind::RepoHeader, 0, "repo")],
        )];
        assert_eq!(index(&spaces).matching(""), Vec::new());
        assert_eq!(index(&spaces).matching("   "), Vec::new());
    }

    fn folders_are_never_hits() {
        let local = host("local", "This computer");
        let spaces = [space(
            &local,
            "p",
            "p",
            vec![row("folder", RowKind::Folder, 0, "Stuff")],
        )];
        assert_eq!(index(&spaces).matching("stuff"), Vec::new());
    }

    fn details_follow_the_row_kind() {
        let local = host("local", "This computer");
        let spaces = [
            space(
                &local,
                "sp",
                "Space",
                vec![
                    row("repo", RowKind::RepoHeader, 0, "acme row"),
                    row("branch", RowKind::Branch, 1, "feat row"),
                    row("under_branch", RowKind::Chat, 2, "first row"),
                    row("under_repo", RowKind::Chat, 1, "second row"),
                ],
            ),
            space(
                &local,
                "solo",
                "Solo",
                vec![row("loose", RowKind::Chat, 0, "third row")],
            ),
        ];
        assert_eq!(
            summary(&index(&spaces).matching("row")),
            vec![
                (HitKind::Repository, "acme row", "repository"),
                (HitKind::Branch, "feat row", "acme row"),
                (HitKind::Thread, "first row", "acme row · feat row"),
                (HitKind::Thread, "second row", "acme row"),
                (HitKind::Thread, "third row", "Solo"),
            ]
        );
    }
}
