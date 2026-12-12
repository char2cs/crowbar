use serde_json::json;
use sidebar::Row;
use slotview::{Action, ActionState, Badge, Item, Subtitle};

use crate::rows::decor::Decor;
use crate::slots::{Decoration, DecorationKind, Target};

const SUBTITLE_SURFACE: &str = "row.subtitle";
const BADGE_SURFACE: &str = "row.badges";
const ACTIONS_SURFACE: &str = "row.actions";

pub(crate) fn decorate(
    row: &mut Row,
    targets: &[Target],
    decor: &Decor<'_>,
) {
    let subtitles = items_on(targets, decor, (SUBTITLE_SURFACE, DecorationKind::Subtitle));
    if !subtitles.is_empty() {
        row.subtitle = Subtitle::from_items(&subtitles);
    }
    row.badges = items_on(targets, decor, (BADGE_SURFACE, DecorationKind::Badge))
        .into_iter()
        .filter_map(badge_of)
        .collect();
    row.actions = actions_of(row.owner.as_deref(), targets, decor);
}

fn actions_of(
    owner: Option<&str>,
    targets: &[Target],
    decor: &Decor<'_>,
) -> Vec<Action> {
    let pushed: Vec<Decoration> = targets
        .iter()
        .flat_map(|target| decor.items(target, ACTIONS_SURFACE))
        .filter(|decoration| decoration.kind == DecorationKind::Actions)
        .collect();
    decor
        .extensions()
        .into_iter()
        .flat_map(|extension| {
            let states: Vec<ActionState> = pushed
                .iter()
                .filter(|decoration| decoration.owner == extension)
                .flat_map(|decoration| action_states(extension, decoration))
                .collect();
            Action::resolve_all(&decor.declared(extension), &states, owner)
        })
        .collect()
}

fn action_states(
    extension: &str,
    decoration: &Decoration,
) -> Vec<ActionState> {
    ActionState::read_all(&decoration.data.to_string()).unwrap_or_else(|error| {
        tracing::warn!(extension, %error, "a row's pushed action state could not be read");
        Vec::new()
    })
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

    const DECLARED: &str = r#"[
        {"id":"git.lock","placement":"menu","on":"stated","label":"Lock"},
        {"id":"git.unlock","placement":"menu","on":"stated","label":"Unlock"},
        {"id":"git.import","placement":"menu","on":"owned","label":"Import"}
    ]"#;

    fn snapshot() -> SnapshotView {
        let lock = json!({"icon": "lock", "tone": "warning", "lead": true, "compact": false});
        let count = json!({"text": "M", "tone": "positive", "lead": false, "compact": true});
        let loud = json!({"tone": "loud", "lead": false, "compact": false});
        let late = json!({"text": "late", "tone": "muted", "mono": false});
        let early = json!({"text": "early", "tone": "muted", "mono": true});
        let subtitles = [subtitle(&late, 5), subtitle(&early, 1)];
        let badges = [badge(&lock), badge(&count), badge(&loud)];
        let pushed = [json!({"kind": "actions", "data": [{"id": "git.lock", "enabled": false}]})];
        let entries = [
            entry("row.subtitle", &subtitles),
            entry("row.badges", &badges),
            entry("row.actions", &pushed),
        ];
        serde_json::from_value(json!({"revision": 1, "entries": entries})).unwrap()
    }

    fn decorated_by(
        targets: &[Target],
        owner: Option<&str>,
    ) -> Row {
        let slots = SlotStore::default();
        slots.open_space("p");
        slots.load("p", snapshot());
        let icons = IconCache::default();
        let declared = Action::read_all(DECLARED)
            .unwrap_or_default()
            .into_iter()
            .map(|action| action.of_extension("git", "Git"))
            .collect();
        let decor = Decor::new(("p", &slots, &icons), BTreeSet::new()).declaring(declared);
        let mut row = Row::new("f", RowKind::Folder, 0, "f");
        row.owner = owner.map(str::to_owned);
        decorate(&mut row, targets, &decor);
        row
    }

    #[test]
    fn subtitles_keep_the_store_order_and_a_lead_badge_is_found() {
        let row = decorated_by(&[Target::new(TargetKind::Folder, "f")], None);
        let text = |at: usize| row.subtitle.line(at).map(|line| line[0].text.clone());
        assert_eq!(row.subtitle.len(), 2);
        assert_eq!(text(0).as_deref(), Some("late"));
        assert_eq!(text(1).as_deref(), Some("early"));
        assert_eq!(row.badges.len(), 2, "an unknown tone is skipped");
        assert!(row.badges.iter().any(|badge| badge.lead));
    }

    type Case = (
        &'static str,
        TargetKind,
        Option<&'static str>,
        &'static [(&'static str, bool)],
    );

    const CASES: &[Case] = &[
        (
            "an owned row shows pushed and owned items",
            TargetKind::Folder,
            Some("git"),
            &[("git.lock", false), ("git.import", true)],
        ),
        (
            "owned items need an owned row",
            TargetKind::Folder,
            None,
            &[("git.lock", false)],
        ),
        (
            "nothing pushed leaves the row plain",
            TargetKind::Thread,
            None,
            &[],
        ),
    ];

    #[test]
    fn pushed_state_picks_the_declared_actions_a_row_shows() {
        for (name, kind, owner, expected) in CASES {
            let row = decorated_by(&[Target::new(*kind, "f")], *owner);
            let shown: Vec<(&str, bool)> = row
                .actions
                .iter()
                .map(|action| (action.id.as_str(), action.enabled))
                .collect();
            assert_eq!(shown, *expected, "{name}");
            let plain = *kind == TargetKind::Thread;
            assert_eq!(
                row.subtitle.is_empty() && row.badges.is_empty(),
                plain,
                "{name}"
            );
        }
    }
}
