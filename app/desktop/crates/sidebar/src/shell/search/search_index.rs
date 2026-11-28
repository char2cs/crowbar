use crate::shell::{Host, HostId, Row, RowKind};

use super::{HitKind, HitTarget, SearchHit, SearchSpace};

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
    let mut ancestry: Vec<&Row> = Vec::new();
    space
        .rows
        .iter()
        .filter_map(|row| {
            let parent = ancestry.iter().rposition(|above| above.depth < row.depth);
            ancestry.truncate(parent.map_or(0, |at| at + 1));
            let listed = row.operation.is_none();
            let found = listed.then(|| entry(space, shown, &ancestry, row));
            ancestry.push(row);
            found.flatten()
        })
        .collect()
}

fn entry(
    space: &SearchSpace,
    shown: &HostId,
    ancestry: &[&Row],
    row: &Row,
) -> Option<(String, SearchHit)> {
    let kind = HitKind::of(row)?;
    let detail = detail(kind, space, ancestry, row);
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
        target: HitTarget::of(ancestry, row),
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
    ancestry: &[&Row],
    row: &Row,
) -> String {
    let mut nearest = ancestry.iter().rev().copied();
    let header = nearest.clone().find(|row| row.kind == RowKind::RepoHeader);
    let owner = header.map_or(space.project.name.as_str(), |row| row.label.as_str());
    match kind {
        HitKind::Repository => "repository".to_owned(),
        HitKind::Branch => owner.to_owned(),
        HitKind::Thread => {
            let branch = branch_of(row).or_else(|| nearest.find_map(branch_of));
            thread_detail(owner, branch)
        },
    }
}

fn branch_of(row: &Row) -> Option<&str> {
    let workspace = row.workspace.as_ref()?;
    Some(workspace.branch.as_str()).filter(|branch| !branch.is_empty())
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

#[cfg(test)]
mod tests {
    use super::*;
    use crate::shell::{
        HostKind, HostState, Lock, Mark, Operation, OperationPhase, Project, ProjectId, Workspace,
        WorkspaceStatus,
    };

    type Check = fn();

    const CASES: [Check; 6] = [
        a_row_is_described_by_its_own_ancestors_only,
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
                worktree(("main", 1), ("main", "main")),
                row("thread", RowKind::Chat, 2, "Explain the ledger"),
            ],
        );
        let asynx = space(
            &remote,
            "asynx",
            "asynx",
            vec![
                row("repo", RowKind::RepoHeader, 0, "asynx"),
                worktree(
                    ("ledger", 1),
                    ("feature/ledger-stores", "feature/ledger-stores"),
                ),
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
                    worktree(("branch", 1), ("feat row", "feat row")),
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

    fn a_row_is_described_by_its_own_ancestors_only() {
        let local = host("local", "This computer");
        let spaces = [space(
            &local,
            "sp",
            "Space",
            vec![
                row("a", RowKind::RepoHeader, 0, "alpha"),
                worktree(("fa", 1), ("fa", "feature/a")),
                row("deep", RowKind::Chat, 2, "deep row"),
                row("folder", RowKind::Folder, 2, "Stuff"),
                row("deeper", RowKind::Chat, 3, "deeper row"),
                row("sibling", RowKind::Chat, 1, "sibling row"),
                row("b", RowKind::RepoHeader, 0, "beta"),
                row("other", RowKind::Chat, 1, "other row"),
                row("loose", RowKind::Chat, 0, "loose row"),
            ],
        )];
        assert_eq!(
            summary(&index(&spaces).matching(" row")),
            vec![
                (HitKind::Thread, "deep row", "alpha · feature/a"),
                (HitKind::Thread, "deeper row", "alpha · feature/a"),
                (HitKind::Thread, "sibling row", "alpha"),
                (HitKind::Thread, "other row", "beta"),
                (HitKind::Thread, "loose row", "Space"),
            ]
        );
    }

    fn worktree(
        (id, depth): (&str, u8),
        (label, branch): (&str, &str),
    ) -> Row {
        let mut row = row(id, RowKind::Branch, depth, label);
        row.workspace = Some(Workspace {
            status: WorkspaceStatus::New,
            branch: branch.into(),
            added: 0,
            deleted: 0,
            held_by_path: None,
        });
        row
    }

    fn checkout_as_emitted() -> Vec<Row> {
        let mut locked = worktree(("main-owner", 1), ("main", "main"));
        locked.lock = Lock::Locked;
        let mut pending = row("pending", RowKind::Chat, 1, "New stores thread");
        pending.operation = Some(Operation {
            label: pending.label.clone(),
            phase: OperationPhase::Running,
        });
        vec![
            row("repo", RowKind::RepoHeader, 0, "acme"),
            locked,
            worktree(("titled", 1), ("Fix the ledger", "feature/stores")),
            row("nested", RowKind::Chat, 2, "Why does it fail"),
            worktree(("wip", 1), ("wip", "wip")),
            pending,
        ]
    }

    type Expected<'a> = &'a [(HitKind, &'a str, &'a str)];

    const EMITTED_CASES: [(&str, Expected<'_>); 4] = [
        (
            "stores",
            &[
                (HitKind::Thread, "Fix the ledger", "acme · feature/stores"),
                (HitKind::Thread, "Why does it fail", "acme · feature/stores"),
            ],
        ),
        (
            "fix the",
            &[(HitKind::Thread, "Fix the ledger", "acme · feature/stores")],
        ),
        ("main", &[(HitKind::Branch, "main", "acme")]),
        ("wip", &[(HitKind::Branch, "wip", "acme")]),
    ];

    #[test]
    fn only_containers_unfold_instead_of_opening() {
        let local = host("local", "This computer");
        let spaces = [space(&local, "sp", "Space", checkout_as_emitted())];
        let hits = index(&spaces).matching("acme");
        let targets: Vec<(&str, &HitTarget)> = hits
            .iter()
            .map(|hit| (hit.title.as_str(), &hit.target))
            .collect();
        let repo = HitTarget::Unfolds(vec!["repo".into()]);
        let locked = HitTarget::Unfolds(vec!["repo".into(), "main-owner".into()]);
        let expected = [
            ("acme", &repo),
            ("main", &locked),
            ("Fix the ledger", &HitTarget::Opens),
            ("Why does it fail", &HitTarget::Opens),
            ("wip", &HitTarget::Opens),
        ];
        assert_eq!(targets, expected);
    }

    #[test]
    fn rows_as_the_store_emits_them_are_found_by_title_and_branch() {
        let local = host("local", "This computer");
        let spaces = [space(&local, "sp", "Space", checkout_as_emitted())];
        for (query, expected) in EMITTED_CASES {
            let hits = index(&spaces).matching(query);
            assert_eq!(summary(&hits), expected, "{query}");
        }
    }
}
