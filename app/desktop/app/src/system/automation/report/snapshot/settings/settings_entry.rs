use serde::Serialize;
use settingsview::Shown;

use crate::system::automation::report::snapshot::settings::setting_group::SettingGroup;
use crate::system::automation::report::snapshot::settings::setting_row::SettingRow;

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub(crate) struct SettingsEntry {
    page: String,
    search: String,
    rows: Vec<SettingRow>,
    cards: Vec<SettingGroup>,
    #[serde(skip_serializing_if = "Option::is_none")]
    dialog: Option<SettingGroup>,
}

impl SettingsEntry {
    pub(crate) fn of(shown: Shown) -> Self {
        Self {
            page: shown.page,
            search: shown.search,
            rows: SettingRow::listed(shown.rows),
            cards: shown.cards.into_iter().map(SettingGroup::of).collect(),
            dialog: shown.dialog.map(SettingGroup::of),
        }
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use daemonapi::FakeDaemon;
    use gpui::TestAppContext;
    use serde_json::{Value, json};
    use settingsview::{ShownGroup, ShownRow};

    use super::*;
    use crate::shell::shell_view::test_support::{Opened, connected};
    use crate::system::automation::drive::outcome::Outcome;
    use crate::system::automation::input::pointer::click::Click;
    use crate::system::automation::input::pointer::click_button::ClickButton;
    use crate::system::automation::input::pointer::mouse;
    use crate::system::automation::report::snapshot::of_window;

    const CONTRIBUTED: &str = r#"{"extensions":[{"id":"workflow","name":"Workflow"}]}"#;
    const LISTED: &str = concat!(
        r#"{"extensions":[{"id":"workflow","name":"Workflow","desired":"disabled","state":"off"}],"#,
        r#""safeMode":{"active":false,"blamed":[]}}"#,
    );
    const GRANTS: &str = r#"[
        {"extension":"workflow","capability":"mcp","state":"revoked"},
        {"extension":"workflow","capability":"instructions","state":"needs-approval"}
    ]"#;
    const SWITCH: &str = "flag-workflow-enabled";
    const TURN_ON: &str = "settings-review-go-0";

    struct Driven {
        opened: Opened,
        daemon: Arc<FakeDaemon>,
    }

    fn font_size() -> ShownRow {
        ShownRow {
            key: "font.size".into(),
            label: "Font size".into(),
            value: "15".into(),
        }
    }

    fn about() -> ShownGroup {
        ShownGroup {
            title: "About".into(),
            rows: Vec::new(),
        }
    }

    #[test]
    fn the_shown_page_serialises_with_its_search_and_rows() {
        let entry = SettingsEntry::of(Shown {
            page: "appearance".into(),
            search: "fo".into(),
            rows: vec![font_size()],
            cards: vec![about()],
            dialog: None,
        });
        assert_eq!(
            serde_json::to_string(&entry).unwrap(),
            r#"{"page":"appearance","search":"fo","rows":[{"key":"font.size","label":"Font size","value":"15"}],"cards":[{"title":"About","rows":[]}]}"#
        );
    }

    fn driven(cx: &mut TestAppContext) -> Driven {
        let daemon = FakeDaemon::shared();
        daemon.ok("GET", "/v1/extensions/contributions", CONTRIBUTED);
        daemon.ok("GET", "/v1/extensions", LISTED);
        daemon.ok("GET", "/v1/permissions", GRANTS);
        daemon.ok("GET", "/v1/settings", "[]");
        daemon.ok("POST", "/v1/permissions", r#""workflow:mcp""#);
        daemon.ok("POST", "/v1/extensions/workflow/enable", r#""workflow""#);
        let opened = connected(cx, &daemon);
        Driven { opened, daemon }
    }

    fn click(
        cx: &mut TestAppContext,
        driven: &mut Driven,
        target: &str,
    ) {
        let window = cx.update(|cx| cx.windows()[0]);
        let click = Click {
            target: target.to_owned(),
            button: ClickButton::Left,
            count: None,
        };
        let outcome = cx.update(|cx| mouse::click(window, &click, cx));
        assert_eq!(outcome, Outcome::Done, "{target}");
        let sent = driven.opened.streams.spawn(async {});
        driven.opened.streams.block_on(sent).unwrap();
        cx.run_until_parked();
    }

    fn reported(cx: &mut TestAppContext) -> Value {
        let window = cx.update(|cx| cx.windows()[0]);
        let taken = cx.update(|cx| of_window(window, cx)).unwrap();
        serde_json::to_value(taken).unwrap()
    }

    fn decided(driven: &Driven) -> Vec<Value> {
        let seen = driven.daemon.seen().into_iter();
        seen.filter(|seen| seen.method != "GET")
            .map(|seen| json!([seen.method, seen.path, seen.body]))
            .collect()
    }

    #[gpui::test]
    fn switching_an_extension_on_asks_and_turn_on_approves_all_it_asks_for(
        cx: &mut TestAppContext
    ) {
        let mut driven = driven(cx);
        click(cx, &mut driven, "sidebar-settings");
        click(cx, &mut driven, "rail-extension-workflow");
        click(cx, &mut driven, SWITCH);
        let shown = reported(cx);
        let dialog = &shown["settings"]["dialog"];
        assert_eq!(dialog["title"].as_str(), Some("Turn on Workflow?"));
        let rows = dialog["rows"].as_array().unwrap();
        let asked: Vec<&str> = rows
            .iter()
            .filter_map(|row| row["value"].as_str())
            .collect();
        assert!(
            asked.contains(&"Give agents instructions you don't see in the chat."),
            "{asked:?}"
        );
        assert_eq!(
            decided(&driven),
            Vec::<Value>::new(),
            "nothing is switched yet"
        );
        click(cx, &mut driven, TURN_ON);
        assert_eq!(reported(cx)["settings"]["dialog"], Value::Null);
        let mcp = json!({"extension": "workflow", "grant": "mcp"});
        assert_eq!(
            decided(&driven),
            [
                json!(["POST", "/v1/permissions", mcp]),
                json!(["POST", "/v1/extensions/workflow/enable", null]),
            ]
        );
    }
}
