use settings::ReviewAdd;

use crate::extensions::declaration::permissions::add_view::AddView;

const DECORATION: &str = "decoration";

pub(crate) fn additions(adds: &[AddView]) -> Vec<ReviewAdd> {
    adds.iter().map(named).fold(Vec::new(), listed)
}

fn named(add: &AddView) -> (&'static str, String) {
    let (kind, own_words) = kind_of(&add.kind);
    let placed = (add.kind == DECORATION).then(|| place_of(&add.title));
    let said = own_words.or(placed);
    (kind, said.map_or_else(|| add.title.clone(), str::to_owned))
}

fn kind_of(kind: &str) -> (&'static str, Option<&'static str>) {
    match kind {
        DECORATION => ("Details", None),
        "action" => ("Actions", None),
        "ide-tab" => ("Tabs", None),
        "sidebar" => ("Sidebar panels", None),
        "modal" => ("Dialogs", None),
        "command" => ("Command palette", None),
        "attachment-type" => ("Attachments", None),
        "setting" => ("Settings", None),
        "folder" => ("Folders", Some("Adds folders of its own")),
        "view" => ("Pages", Some("Opens pages of its own")),
        "block-renderer" => ("Code blocks", Some("Draws some code blocks its own way")),
        "setting-page" => ("Settings page", Some("Has its own settings page")),
        _ => (
            "Other additions",
            Some("This version of Crowbar has no name for them"),
        ),
    }
}

fn place_of(surface: &str) -> &'static str {
    match surface {
        "row.subtitle" => "Text on sidebar rows",
        "row.badges" => "Badges on sidebar rows",
        "thread-header.chips" => "Labels in chat headers",
        "thread.notices" => "Notices in chats",
        _ => "Details in other places",
    }
}

fn listed(
    mut adds: Vec<ReviewAdd>,
    (kind, name): (&'static str, String),
) -> Vec<ReviewAdd> {
    match adds.iter_mut().find(|add| add.kind == kind) {
        Some(held) if held.names.contains(&name) => {},
        Some(held) => held.names.push(name),
        None => adds.push(ReviewAdd {
            kind,
            names: vec![name],
        }),
    }
    adds
}

#[cfg(test)]
mod tests {
    use std::collections::BTreeSet;

    use super::*;
    use crate::slots::SnapshotView;

    const WIRE: &str = include_str!("../../../../../../../../testdata/wire.json");

    fn read(adds: &[(&str, &str)]) -> Vec<(&'static str, String)> {
        let adds: Vec<AddView> = adds
            .iter()
            .map(|(kind, title)| AddView {
                kind: (*kind).to_owned(),
                title: (*title).to_owned(),
            })
            .collect();
        let listed = additions(&adds).into_iter();
        listed.map(|add| (add.kind, add.names.join(", "))).collect()
    }

    fn each_kind_the_engine_emits_reads_as_plain_words() {
        let cases = [
            (("folder", "owner"), ("Folders", "Adds folders of its own")),
            (
                ("decoration", "row.subtitle"),
                ("Details", "Text on sidebar rows"),
            ),
            (("action", "Pull"), ("Actions", "Pull")),
            (("ide-tab", "Board"), ("Tabs", "Board")),
            (("view", "board"), ("Pages", "Opens pages of its own")),
            (("sidebar", "Changes"), ("Sidebar panels", "Changes")),
            (("modal", "Archive board"), ("Dialogs", "Archive board")),
            (("command", "Sync"), ("Command palette", "Sync")),
            (("attachment-type", "Note"), ("Attachments", "Note")),
            (
                ("block-renderer", "workflow-chart"),
                ("Code blocks", "Draws some code blocks its own way"),
            ),
            (("setting", "Font"), ("Settings", "Font")),
            (
                ("setting-page", "ui/settings.html"),
                ("Settings page", "Has its own settings page"),
            ),
            (
                ("telepathy", "mind.waves"),
                (
                    "Other additions",
                    "This version of Crowbar has no name for them",
                ),
            ),
        ];
        for (add, (kind, names)) in cases {
            assert_eq!(read(&[add]), [(kind, names.to_owned())], "{add:?}");
        }
    }

    fn a_kind_is_one_entry_that_says_each_name_once_in_the_order_given() {
        let listed = read(&[
            ("action", "Lock"),
            ("setting", "Font"),
            ("action", "Discard…"),
            ("action", "Lock"),
            ("later", "a.b"),
            ("newest", "c.d"),
            ("view", "board"),
            ("view", "task"),
        ]);
        let wanted = [
            ("Actions", "Lock, Discard…"),
            ("Settings", "Font"),
            (
                "Other additions",
                "This version of Crowbar has no name for them",
            ),
            ("Pages", "Opens pages of its own"),
        ];
        assert_eq!(listed, wanted.map(|(kind, names)| (kind, names.to_owned())));
    }

    fn decorated() -> BTreeSet<String> {
        let mut wire: serde_json::Value = serde_json::from_str(WIRE).unwrap();
        let sent = wire["rest"]["decorations"]["data"].take();
        let sent: SnapshotView = serde_json::from_value(sent).unwrap();
        let entries = sent.entries.into_iter();
        let entries = entries.filter(|entry| entry.items.iter().all(|item| item.kind != "actions"));
        entries.map(|entry| entry.surface).collect()
    }

    fn every_place_the_contract_decorates_has_words_and_an_unknown_one_reads_too() {
        let read_at = |place: &str| read(&[("decoration", place)]).remove(0).1;
        let words: BTreeSet<String> = decorated().iter().map(|place| read_at(place)).collect();
        assert_eq!(
            words.into_iter().collect::<Vec<_>>(),
            [
                "Badges on sidebar rows",
                "Labels in chat headers",
                "Notices in chats",
                "Text on sidebar rows",
            ]
        );
        assert_eq!(read_at("moon.craters"), "Details in other places");
    }

    const CASES: [fn(); 3] = [
        each_kind_the_engine_emits_reads_as_plain_words,
        a_kind_is_one_entry_that_says_each_name_once_in_the_order_given,
        every_place_the_contract_decorates_has_words_and_an_unknown_one_reads_too,
    ];

    #[test]
    fn what_an_extension_adds_is_told_without_an_internal_name() {
        for case in CASES {
            case();
        }
    }
}
