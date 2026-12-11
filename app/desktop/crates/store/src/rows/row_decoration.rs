use serde_json::json;
use sidebar::Row;
use slotview::{Badge, Item, Subtitle};

use crate::rows::decor::Decor;
use crate::slots::{Decoration, DecorationKind, Target};

const SUBTITLE_SURFACE: &str = "row.subtitle";
const BADGE_SURFACE: &str = "row.badges";

pub(crate) fn decorate(
    row: &mut Row,
    targets: &[Target],
    decor: &Decor<'_>,
) {
    let mut subtitles = items_on(targets, decor, (SUBTITLE_SURFACE, DecorationKind::Subtitle));
    subtitles.sort_by_key(priority_of);
    if !subtitles.is_empty() {
        row.subtitle = Subtitle::from_items(&subtitles);
    }
    row.badges = items_on(targets, decor, (BADGE_SURFACE, DecorationKind::Badge))
        .into_iter()
        .filter_map(badge_of)
        .collect();
}

fn items_on(
    targets: &[Target],
    decor: &Decor<'_>,
    (surface, kind): (&str, DecorationKind),
) -> Vec<Item> {
    targets
        .iter()
        .flat_map(|target| decor.items(target, surface))
        .filter(|decoration| decoration.kind == kind)
        .filter_map(|decoration| item_of(&decoration))
        .collect()
}

fn item_of(decoration: &Decoration) -> Option<Item> {
    let case = match decoration.kind {
        DecorationKind::Subtitle => "subtitle",
        DecorationKind::Badge => "badge",
        DecorationKind::Chip | DecorationKind::Notice | DecorationKind::Actions => return None,
    };
    serde_json::from_value(json!({ case: &decoration.data })).ok()
}

fn priority_of(item: &Item) -> i32 {
    match item {
        Item::Subtitle { priority, .. } => *priority,
        Item::Badge(_) => 0,
    }
}

fn badge_of(item: Item) -> Option<Badge> {
    match item {
        Item::Badge(badge) => Some(badge),
        Item::Subtitle { .. } => None,
    }
}

#[cfg(test)]
mod tests {
    use std::collections::BTreeSet;

    use serde_json::{Value, json};
    use sidebar::RowKind;

    use super::*;
    use crate::live::IconCache;
    use crate::slots::{SlotStore, SnapshotView, TargetKind};

    fn subtitle(
        segment: &Value,
        priority: i32,
    ) -> Value {
        json!({"kind": "subtitle", "data": {"segments": [segment], "priority": priority}})
    }

    fn badge(data: &Value) -> Value {
        json!({"kind": "badge", "data": data})
    }

    fn entry(
        surface: &str,
        items: &[Value],
    ) -> Value {
        json!({"owner": "git", "targetKind": "folder", "targetId": "f",
            "surface": surface, "items": items})
    }

    fn snapshot() -> SnapshotView {
        let lock = json!({"icon": "lock", "tone": "warning", "lead": true, "compact": false});
        let count = json!({"text": "M", "tone": "positive", "lead": false, "compact": true});
        let loud = json!({"tone": "loud", "lead": false, "compact": false});
        let late = json!({"text": "late", "tone": "muted", "mono": false});
        let early = json!({"text": "early", "tone": "muted", "mono": true});
        let subtitles = [subtitle(&late, 5), subtitle(&early, 1)];
        let badges = [badge(&lock), badge(&count), badge(&loud)];
        let entries = [
            entry("row.subtitle", &subtitles),
            entry("row.badges", &badges),
        ];
        serde_json::from_value(json!({"revision": 1, "entries": entries})).unwrap()
    }

    fn decorated(targets: &[Target]) -> Row {
        let slots = SlotStore::default();
        slots.open_space("p");
        slots.load("p", snapshot());
        let icons = IconCache::default();
        let decor = Decor::new(("p", &slots, &icons), BTreeSet::new());
        let mut row = Row::new("f", RowKind::Folder, 0, "f");
        decorate(&mut row, targets, &decor);
        row
    }

    #[test]
    fn subtitles_rotate_by_priority_and_a_lead_badge_is_found() {
        let row = decorated(&[Target::new(TargetKind::Folder, "f")]);
        let text = |at: usize| row.subtitle.line(at).map(|line| line[0].text.clone());
        assert_eq!(row.subtitle.len(), 2);
        assert_eq!(text(0).as_deref(), Some("early"));
        assert_eq!(text(1).as_deref(), Some("late"));
        assert_eq!(row.badges.len(), 2, "an unknown tone is skipped");
        assert!(row.has_lead_badge());
    }

    #[test]
    fn a_target_nothing_was_pushed_to_leaves_the_row_plain() {
        let row = decorated(&[Target::new(TargetKind::Thread, "t")]);
        assert!(row.subtitle.is_empty());
        assert_eq!(row.badges, []);
        assert!(!row.has_lead_badge());
    }
}
