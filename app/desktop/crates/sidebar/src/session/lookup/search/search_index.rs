use crate::session::{Host, HostId, Row};

use super::hit::hit_detail;
use super::search_entry::SearchEntry;
use super::{HitKind, HitTarget, SearchHit, SearchSpace};

#[derive(Debug, Clone, Default)]
pub struct SearchIndex {
    entries: Vec<SearchEntry>,
}

impl SearchIndex {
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
            .filter(|entry| entry.text.contains(needle.as_str()))
            .map(|entry| entry.hit.clone())
            .collect()
    }

    pub fn threads_matching(
        &self,
        query: &str,
    ) -> Vec<SearchHit> {
        let needle = query.trim().to_lowercase();
        if needle.is_empty() {
            return Vec::new();
        }
        self.entries
            .iter()
            .filter(|entry| entry.hit.kind == HitKind::Thread)
            .filter(|entry| entry.text.contains(&needle) || entry.within.contains(&needle))
            .map(|entry| entry.hit.clone())
            .collect()
    }
}

fn space_entries(
    space: &SearchSpace,
    shown: &HostId,
) -> Vec<SearchEntry> {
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
) -> Option<SearchEntry> {
    let kind = HitKind::of(ancestry, row)?;
    let detail = hit_detail::of(kind, space, (ancestry, row));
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
        activity: row.activity,
        lead_icon: lead_icon(kind, row),
    };
    let around: Vec<&str> = ancestry.iter().map(|row| row.label.as_str()).collect();
    Some(SearchEntry {
        text: matched,
        within: around.join("\n").to_lowercase(),
        hit,
    })
}

fn lead_icon(
    kind: HitKind,
    row: &Row,
) -> Option<String> {
    if kind != HitKind::Folder {
        return None;
    }
    row.badges.iter().find(|badge| badge.lead)?.icon.clone()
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

#[cfg(test)]
mod tests {
    use slotview::{Badge, Item, Segment, Subtitle, Tone};

    use super::*;
    use crate::session::{
        HostKind, HostState, Mark, Operation, OperationPhase, Project, ProjectId, RowKind,
    };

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
        name: &str,
        rows: Vec<Row>,
    ) -> SearchSpace {
        let project = Project {
            id: ProjectId::from(name),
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
        (id, kind, depth): (&str, RowKind, u8),
        label: &str,
    ) -> Row {
        Row::new(id, kind, depth, label)
    }

    fn owned(
        mut row: Row,
        style: &str,
    ) -> Row {
        row.owner = Some("git".into());
        if style.is_empty() {
            return row;
        }
        let segment = Segment {
            text: style.into(),
            tone: Tone::Muted,
            mono: true,
        };
        let item = Item::Subtitle {
            segments: vec![segment],
            priority: 0,
        };
        row.subtitle = Subtitle::from_items(&[item]);
        row
    }

    fn locked(mut row: Row) -> Row {
        row.badges = vec![Badge {
            icon: Some("lock".into()),
            text: None,
            tone: Tone::Warning,
            tooltip: None,
            lead: true,
            compact: false,
        }];
        row
    }

    fn index(spaces: &[SearchSpace]) -> SearchIndex {
        SearchIndex::new(spaces, &HostId::from("local"))
    }

    fn summary(hits: &[SearchHit]) -> Vec<(HitKind, &str, &str)> {
        hits.iter()
            .map(|hit| (hit.kind, hit.title.as_str(), hit.detail.as_str()))
            .collect()
    }

    fn drawn_by_git() -> Vec<Row> {
        let mut pending = row(("pending", RowKind::Chat, 1), "New stores thread");
        pending.operation = Some(Operation {
            label: pending.label.clone(),
            phase: OperationPhase::Running,
            id: None,
            detail: None,
            dismissible: true,
        });
        vec![
            owned(row(("repo", RowKind::Folder, 0), "acme"), ""),
            locked(owned(row(("main", RowKind::Folder, 1), "main"), "main")),
            owned(
                row(("titled", RowKind::Chat, 1), "Fix the ledger"),
                "feature/stores",
            ),
            row(("nested", RowKind::Chat, 2), "Why does it fail"),
            owned(row(("wip", RowKind::Folder, 1), "wip"), "wip"),
            row(("user", RowKind::Folder, 0), "Stuff"),
            row(("loose", RowKind::Chat, 0), "loose ledger"),
            pending,
        ]
    }

    type Expected<'a> = &'a [(HitKind, &'a str, &'a str)];

    const CASES: [(&str, Expected<'_>); 8] = [
        (
            "ledger",
            &[
                (HitKind::Thread, "Fix the ledger", "acme · feature/stores"),
                (HitKind::Thread, "loose ledger", "Space"),
            ],
        ),
        (
            "FIX THE",
            &[(HitKind::Thread, "Fix the ledger", "acme · feature/stores")],
        ),
        (
            "fail",
            &[(HitKind::Thread, "Why does it fail", "acme · feature/stores")],
        ),
        ("main", &[(HitKind::Folder, "main", "acme")]),
        ("wip", &[(HitKind::Folder, "wip", "acme")]),
        (
            "acme",
            &[
                (HitKind::Root, "acme", ""),
                (HitKind::Folder, "main", "acme"),
                (HitKind::Thread, "Fix the ledger", "acme · feature/stores"),
                (HitKind::Thread, "Why does it fail", "acme · feature/stores"),
                (HitKind::Folder, "wip", "acme"),
            ],
        ),
        ("stuff", &[]),
        ("stores thread", &[]),
    ];

    #[test]
    fn hits_are_derived_from_ownership_and_style_alone() {
        let local = host("local", "This computer");
        let spaces = [space(&local, "Space", drawn_by_git())];
        for (query, expected) in CASES {
            assert_eq!(
                summary(&index(&spaces).matching(query)),
                expected,
                "{query}"
            );
        }
    }

    #[test]
    fn threads_are_found_by_what_they_are_in_and_nothing_else_is() {
        let mut rows = drawn_by_git();
        rows.push(row(("shelf", RowKind::Folder, 0), "Someday"));
        rows.push(row(("kept", RowKind::Chat, 1), "Dark mode"));
        let index = index(&[space(&host("local", "This computer"), "home", rows)]);
        let cases: [(&str, &[&str]); 5] = [
            ("someday", &["Dark mode"]),
            ("acme", &["Fix the ledger", "Why does it fail"]),
            ("feature/", &["Fix the ledger", "Why does it fail"]),
            ("wip", &[]),
            (" ", &[]),
        ];
        for (query, wanted) in cases {
            let hits = index.threads_matching(query);
            let titles: Vec<&str> = hits.iter().map(|hit| hit.title.as_str()).collect();
            assert_eq!(titles, wanted, "{query:?}");
        }
    }

    #[test]
    fn a_locked_folder_hit_carries_its_lead_icon_and_the_others_none() {
        let local = host("local", "This computer");
        let spaces = [space(&local, "Space", drawn_by_git())];
        let hits = index(&spaces).matching("acme");
        let icons: Vec<Option<&str>> = hits.iter().map(|hit| hit.lead_icon.as_deref()).collect();
        assert_eq!(icons, [None, Some("lock"), None, None, None]);
    }

    #[test]
    fn a_hit_unfolds_to_its_folder_or_opens() {
        let local = host("local", "This computer");
        let spaces = [space(&local, "Space", drawn_by_git())];
        let hits = index(&spaces).matching("acme");
        let targets: Vec<(&str, &HitTarget)> = hits
            .iter()
            .map(|hit| (hit.title.as_str(), &hit.target))
            .collect();
        let root = HitTarget::Unfolds(vec!["repo".into()]);
        let main = HitTarget::Unfolds(vec!["repo".into(), "main".into()]);
        let wip = HitTarget::Unfolds(vec!["repo".into(), "wip".into()]);
        let expected = [
            ("acme", &root),
            ("main", &main),
            ("Fix the ledger", &HitTarget::Opens),
            ("Why does it fail", &HitTarget::Opens),
            ("wip", &wip),
        ];
        assert_eq!(targets, expected);
    }

    #[test]
    fn a_query_matches_across_hosts_and_names_the_host_apart() {
        let local = host("local", "This computer");
        let remote = host("box", "build-box");
        let spaces = [
            space(
                &local,
                "one",
                vec![row(("a", RowKind::Chat, 0), "Explain ledger")],
            ),
            space(
                &remote,
                "two",
                vec![row(("b", RowKind::Chat, 0), "Other ledger")],
            ),
        ];
        let found = index(&spaces);
        assert_eq!(
            summary(&found.matching("LEDGER")),
            [
                (HitKind::Thread, "Explain ledger", "one"),
                (HitKind::Thread, "Other ledger", "two · build-box"),
            ]
        );
        assert_eq!(found.matching("build-box"), Vec::new());
        assert_eq!(found.matching("  "), Vec::new());
        assert_eq!(found.matching(""), Vec::new());
    }
}
