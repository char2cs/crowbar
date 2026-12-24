use std::collections::BTreeMap;
use std::path::Path;

use sidebar::{Expansion, FileKind, FileRow};
use slotview::{Ancestor, Badge};

use crate::model::live::FileEntry;
use crate::model::live::PanelState;
use crate::model::sidebar::reads::file::files::FollowedDecorations;
use crate::slots::{Decoration, DecorationKind, OwnerOrder, SlotStore, Target, TargetKind};

const BADGES: &str = "row.badges";

type Decorations<'a> = Option<FollowedDecorations<'a>>;
type Held = (String, Vec<Badge>);
type Owned = (String, Held);

pub(crate) fn of(
    panel: &PanelState,
    workspace: &str,
    decorations: Decorations<'_>,
) -> Vec<FileRow> {
    let ancestors = ancestors_of(panel, decorations);
    level((panel, workspace), "", 0)
        .into_iter()
        .map(|row| FileRow {
            badges: badges_of(&ancestors, &row.path),
            ..row
        })
        .collect()
}

fn badges_of(
    ancestors: &[Ancestor],
    path: &str,
) -> Vec<Badge> {
    ancestors
        .iter()
        .flat_map(|ancestor| ancestor.resolve(path))
        .cloned()
        .collect()
}

fn ancestors_of(
    panel: &PanelState,
    decorations: Decorations<'_>,
) -> Vec<Ancestor> {
    let Some((store, space, root, order)) = decorations else {
        return Vec::new();
    };
    let reported = panel
        .listings
        .values()
        .flatten()
        .flat_map(|entry| badges_at((store, space), &root, &entry.path));
    in_order(by_owner(reported), &order)
        .into_iter()
        .map(|(_, held)| Ancestor::new(held))
        .collect()
}

fn in_order(
    owners: BTreeMap<String, Vec<Held>>,
    order: &OwnerOrder,
) -> Vec<(String, Vec<Held>)> {
    let mut owners: Vec<_> = owners.into_iter().collect();
    owners.sort_by(|(left, _), (right, _)| order.place(left).cmp(&order.place(right)));
    owners
}

fn by_owner(reported: impl Iterator<Item = Owned>) -> BTreeMap<String, Vec<Held>> {
    reported.fold(BTreeMap::new(), |owners, (owner, held)| {
        let mut owners = owners;
        owners.entry(owner).or_default().push(held);
        owners
    })
}

fn badges_at(
    (store, space): (&SlotStore, &str),
    root: &Path,
    path: &str,
) -> Vec<Owned> {
    let absolute = root.join(path);
    let target = Target::new(TargetKind::File, &absolute.to_string_lossy());
    let decorations = store.items(space, &target, BADGES);
    decorations
        .chunk_by(|left, right| left.owner == right.owner)
        .filter_map(|owned| {
            let badges: Vec<Badge> = owned.iter().filter_map(badge_of).collect();
            let owner = owned.first()?.owner.clone();
            (!badges.is_empty()).then(|| (owner, (path.to_owned(), badges)))
        })
        .collect()
}

fn badge_of(decoration: &Decoration) -> Option<Badge> {
    if decoration.kind != DecorationKind::Badge {
        return None;
    }
    serde_json::from_value(decoration.data.clone()).ok()
}

fn level(
    (panel, workspace): (&PanelState, &str),
    directory: &str,
    depth: u8,
) -> Vec<FileRow> {
    let entries = panel.listings.get(directory).map_or_default(Vec::as_slice);
    entries
        .iter()
        .flat_map(|entry| entry_rows((panel, workspace), entry, depth))
        .collect()
}

fn entry_rows(
    (panel, workspace): (&PanelState, &str),
    entry: &FileEntry,
    depth: u8,
) -> Vec<FileRow> {
    let expansion = expansion_of((panel, workspace), entry);
    let mut rows = vec![row(entry, (expansion, depth))];
    if entry.is_directory() && expansion == Expansion::Expanded {
        rows.extend(level(
            (panel, workspace),
            &entry.path,
            depth.saturating_add(1),
        ));
    }
    rows
}

fn expansion_of(
    (panel, workspace): (&PanelState, &str),
    entry: &FileEntry,
) -> Expansion {
    if panel.expansions.contains(workspace, &entry.path) {
        return Expansion::Expanded;
    }
    Expansion::Collapsed
}

fn row(
    entry: &FileEntry,
    (expansion, depth): (Expansion, u8),
) -> FileRow {
    FileRow {
        path: entry.path.clone(),
        name: entry.name.clone(),
        depth,
        kind: kind_of(entry, expansion),
        badges: Vec::new(),
    }
}

fn kind_of(
    entry: &FileEntry,
    expansion: Expansion,
) -> FileKind {
    if entry.is_directory() {
        return FileKind::Directory(expansion);
    }
    FileKind::File
}

#[cfg(test)]
mod tests {
    use std::path::PathBuf;

    use serde_json::json;
    use slotview::Tone;

    use super::*;
    use crate::slots::SnapshotView;

    const W: &str = "w";
    const ROOT: &str = "/work/tree";
    const SPACE: &str = "s";

    fn entry(
        name: &str,
        path: &str,
        kind: &str,
    ) -> FileEntry {
        FileEntry {
            name: name.into(),
            path: path.into(),
            kind: kind.into(),
        }
    }

    fn panel() -> PanelState {
        let mut panel = PanelState::default();
        panel.follow(Some("c".into()));
        panel.listings.insert(
            String::new(),
            vec![
                entry("src", "src", "directory"),
                entry("a.txt", "a.txt", "file"),
            ],
        );
        panel
            .listings
            .insert("src".into(), vec![entry("m.rs", "src/m.rs", "file")]);
        panel.expansions.toggle(W, "src");
        panel
    }

    fn marked(text: &str) -> serde_json::Value {
        json!({"kind": "badge", "data": {"text": text, "tone": "warning", "lead": false, "compact": false}})
    }

    fn dimmed() -> serde_json::Value {
        json!({"kind": "badge", "data": {"tone": "muted", "lead": false, "compact": false}})
    }

    type Reported<'a> = &'a [(&'a str, &'a str, serde_json::Value)];

    fn entry_json(reported: &(&str, &str, serde_json::Value)) -> serde_json::Value {
        let (owner, path, item) = reported;
        json!({
            "owner": owner,
            "targetKind": "file",
            "targetId": format!("{ROOT}/{path}"),
            "surface": BADGES,
            "items": [item],
        })
    }

    fn marked_in<'a>(
        (store, space): (&'a SlotStore, &'a str),
        order: OwnerOrder,
    ) -> FollowedDecorations<'a> {
        (store, space, PathBuf::from(ROOT), order)
    }

    fn slots(reported: Reported<'_>) -> SlotStore {
        let entries: Vec<_> = reported.iter().map(entry_json).collect();
        let snapshot: SnapshotView =
            serde_json::from_value(json!({"revision": 1, "entries": entries})).unwrap();
        let store = SlotStore::default();
        store.open_space(SPACE);
        store.load(SPACE, snapshot);
        store
    }

    fn counts(
        panel: &PanelState,
        store: &SlotStore,
    ) -> Vec<usize> {
        of(
            panel,
            W,
            Some(marked_in((store, SPACE), OwnerOrder::default())),
        )
        .iter()
        .map(|row| row.badges.len())
        .collect()
    }

    #[test]
    fn a_files_badges_come_in_the_extensions_install_order() {
        let store = slots(&[
            ("aa", "a.txt", marked("a")),
            ("git", "a.txt", marked("g")),
            ("zz", "a.txt", marked("z")),
        ]);
        let order = OwnerOrder::of(["git", "zz", "aa"]);
        let rows = of(&panel(), W, Some(marked_in((&store, SPACE), order)));
        let drawn: Vec<Option<&str>> = rows[2]
            .badges
            .iter()
            .map(|badge| badge.text.as_deref())
            .collect();
        assert_eq!(drawn, [Some("g"), Some("z"), Some("a")]);
    }

    #[test]
    fn a_folded_directory_hides_its_children_and_an_unfolded_one_shows_them_deeper() {
        let mut panel = panel();
        panel.expansions.toggle(W, "src");
        assert_eq!(of(&panel, W, None).len(), 2);
        panel.expansions.toggle(W, "src");
        let rows = of(&panel, W, None);
        assert_eq!(
            rows.iter()
                .map(|row| (row.path.as_str(), row.depth))
                .collect::<Vec<_>>(),
            [("src", 0), ("src/m.rs", 1), ("a.txt", 0)]
        );
        assert_eq!(rows[0].kind, FileKind::Directory(Expansion::Expanded));
    }

    #[test]
    fn rows_draw_their_own_badges_or_the_ones_inherited_by_the_ancestor_rule() {
        type Case = (
            &'static str,
            Vec<(&'static str, serde_json::Value)>,
            [usize; 3],
        );
        let cases: [Case; 3] = [
            (
                "own badges",
                vec![("a.txt", marked("U")), ("src/m.rs", marked("M"))],
                [0, 1, 1],
            ),
            (
                "an ignored directory covers what is beneath it",
                vec![("src", dimmed())],
                [1, 1, 0],
            ),
            (
                "a directory reported whole covers what is beneath it",
                vec![("src", marked("U"))],
                [1, 1, 0],
            ),
        ];
        for (name, reported, expected) in cases {
            let reported: Vec<_> = reported
                .into_iter()
                .map(|(path, item)| ("git", path, item))
                .collect();
            assert_eq!(counts(&panel(), &slots(&reported)), expected, "{name}");
        }
    }

    #[test]
    fn a_row_inherits_the_ignored_badge_and_keeps_it_text_less() {
        let store = slots(&[("git", "src", dimmed())]);
        let rows = of(
            &panel(),
            W,
            Some(marked_in((&store, SPACE), OwnerOrder::default())),
        );
        let inherited = &rows[1].badges;
        assert_eq!(inherited.len(), 1);
        assert_eq!(
            (inherited[0].text.as_deref(), inherited[0].tone),
            (None, Tone::Muted)
        );
    }

    #[test]
    fn each_extension_is_resolved_on_its_own_and_with_no_owner_nothing_is_drawn() {
        let store = slots(&[
            ("git", "src", dimmed()),
            ("other", "src", marked("X")),
            ("other", "a.txt", marked("Y")),
        ]);
        let drawn = counts(&panel(), &store);
        assert_eq!(drawn, [2, 2, 1]);
        let none = of(&panel(), W, None);
        assert!(none.iter().all(|row| row.badges.is_empty()));
        let other_space = of(
            &panel(),
            W,
            Some(marked_in((&store, "elsewhere"), OwnerOrder::default())),
        );
        assert!(other_space.iter().all(|row| row.badges.is_empty()));
    }
}
