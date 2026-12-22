use crate::session::Row;

use crate::session::lookup::search::{HitKind, SearchSpace, ownership};

const DETAIL_JOIN: &str = " · ";

pub(in crate::session::lookup::search) fn of(
    kind: HitKind,
    space: &SearchSpace,
    (ancestry, row): (&[&Row], &Row),
) -> String {
    let root = ownership::root_of(ancestry);
    match kind {
        HitKind::Root => String::new(),
        HitKind::Folder => root.map_or_default(|root| root.label.clone()),
        HitKind::Thread => {
            let owner = root.map_or(space.project.name.as_str(), |root| root.label.as_str());
            let chain: Vec<&Row> = ancestry.iter().copied().chain([row]).collect();
            let style = ownership::nested_owned(&chain).and_then(style_label);
            thread_detail(owner, style)
        },
    }
}

fn style_label(row: &Row) -> Option<String> {
    let segments = row.subtitle.line(0)?;
    let text: String = segments
        .iter()
        .map(|segment| segment.text.as_str())
        .collect();
    Some(text).filter(|text| !text.is_empty())
}

fn thread_detail(
    owner: &str,
    style: Option<String>,
) -> String {
    match style {
        Some(style) => format!("{owner}{DETAIL_JOIN}{style}"),
        None => owner.to_owned(),
    }
}

#[cfg(test)]
mod tests {
    use slotview::{Item, Segment, Subtitle, Tone};

    use super::*;
    use crate::session::{Host, HostId, HostKind, HostState, Mark, Project, ProjectId, RowKind};

    fn space() -> SearchSpace {
        let host = Host {
            id: HostId::from("local"),
            name: "This computer".into(),
            kind: HostKind::Local,
            state: HostState::Up,
            endpoint: None,
        };
        let project = Project {
            id: ProjectId::from("p"),
            name: "Space".into(),
            mark: Mark::Fallback,
            host: host.id.clone(),
        };
        SearchSpace {
            host,
            project,
            rows: Vec::new(),
        }
    }

    fn owned(
        kind: RowKind,
        label: &str,
        style: &str,
    ) -> Row {
        let mut row = Row::new(label, kind, 0, label);
        row.owner = Some("git".into());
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

    type Case<'a> = (&'a str, HitKind, Vec<&'a Row>, &'a Row, &'a str);

    fn check(cases: &[Case<'_>]) {
        for (name, kind, ancestry, row, expected) in cases {
            assert_eq!(of(*kind, &space(), (ancestry, row)), *expected, "{name}");
        }
    }

    #[test]
    fn details_name_the_root_and_the_nested_folders_style() {
        let root = owned(RowKind::Folder, "acme", "");
        let branch = owned(RowKind::Chat, "Fix", "feature/x");
        let plain = Row::new("plain", RowKind::Chat, 0, "plain");
        let bare = owned(RowKind::Chat, "Bare", "");
        check(&[
            ("root", HitKind::Root, vec![], &root, ""),
            ("folder", HitKind::Folder, vec![&root], &branch, "acme"),
            ("thread in space", HitKind::Thread, vec![], &plain, "Space"),
            (
                "owned root thread",
                HitKind::Thread,
                vec![],
                &branch,
                "Space",
            ),
            (
                "nested thread",
                HitKind::Thread,
                vec![&root],
                &branch,
                "acme · feature/x",
            ),
            (
                "unstyled thread",
                HitKind::Thread,
                vec![&root],
                &bare,
                "acme",
            ),
            (
                "thread under owned",
                HitKind::Thread,
                vec![&root, &branch],
                &plain,
                "acme · feature/x",
            ),
        ]);
    }
}
